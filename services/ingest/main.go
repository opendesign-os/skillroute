package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/opendesign-os/skillroute/packages/go/dotenv"
	"github.com/opendesign-os/skillroute/packages/go/problem"
	"github.com/opendesign-os/skillroute/services/ingest/internal/app"
	"github.com/opendesign-os/skillroute/services/ingest/internal/clients"
	"github.com/opendesign-os/skillroute/services/ingest/internal/models"
)

const tokenVariable = "SKILLROUTE_TOKEN"

func main() {
	if err := dotenv.Load(); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	root := &cobra.Command{Use: "ingest", Short: "skillroute ingest service", SilenceUsage: true}
	root.AddCommand(serve(), migrate(), admin(), upload(), watch(), contract())
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := root.ExecuteContext(ctx); err != nil {
		os.Exit(1)
	}
}

func serve() *cobra.Command {
	var path string
	command := &cobra.Command{Use: "serve", Short: "Start the management API and background jobs", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			config, err := app.Load(path)
			if err != nil {
				return err
			}
			service, err := app.Open(command.Context(), config)
			if err != nil {
				return err
			}
			defer func() { _ = service.Close() }()
			service.Log.Info("ingest service started", "address", config.Address())
			return service.Serve(command.Context(), config.Address())
		}}
	command.Flags().StringVar(&path, "config", "config.yaml", "configuration file")
	return command
}

func migrate() *cobra.Command {
	var path string
	command := &cobra.Command{Use: "migrate", Short: "Apply database migrations, including the job queue tables", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			database, err := app.Database(path)
			if err != nil {
				return err
			}
			if err := app.Migrate(command.Context(), database); err != nil {
				return err
			}
			_, err = fmt.Fprintln(command.OutOrStdout(), "Database is up to date")
			return err
		}}
	command.Flags().StringVar(&path, "config", "config.yaml", "configuration file")
	return command
}

func admin() *cobra.Command {
	var path string
	command := &cobra.Command{Use: "admin <email>", Short: "Grant the system admin role to the account with this email, joining it to the system tenant first if needed", Args: cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, args []string) error {
			database, err := app.Database(path)
			if err != nil {
				return err
			}
			if err := app.Recover(command.Context(), database, args[0]); err != nil {
				return err
			}
			_, err = fmt.Fprintln(command.OutOrStdout(), args[0], "is a system admin")
			return err
		}}
	command.Flags().StringVar(&path, "config", "config.yaml", "configuration file")
	return command
}

func contract() *cobra.Command {
	return &cobra.Command{Use: "openapi", Short: "Print the API contract", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			document, err := app.Contract()
			if err != nil {
				return err
			}
			_, err = fmt.Fprintln(command.OutOrStdout(), string(document))
			return err
		}}
}

func upload() *cobra.Command {
	command := &cobra.Command{Use: "import <directory>", Short: "Snapshot a local directory and upload it to the ingest service", Args: cobra.ExactArgs(1)}
	destination := uploader(command)
	command.RunE = func(command *cobra.Command, args []string) error {
		return destination.send(command.Context(), args[0])
	}
	return command
}

func watch() *cobra.Command {
	command := &cobra.Command{Use: "watch <directory>", Short: "Upload a directory, then watch it and upload a new snapshot on every change", Args: cobra.ExactArgs(1)}
	destination := uploader(command)
	command.RunE = func(command *cobra.Command, args []string) error {
		ctx, directory := command.Context(), args[0]
		if err := destination.send(ctx, directory); err != nil {
			return err
		}
		_, _ = fmt.Fprintf(destination.out, "Watching %s; press Ctrl+C to stop\n", directory)
		return clients.Watch(ctx, directory, time.Second, func() {
			if err := destination.send(ctx, directory); err != nil {
				_, _ = fmt.Fprintln(command.ErrOrStderr(), err)
			}
		})
	}
	return command
}

type target struct {
	server    string
	namespace string
	channel   string
	client    *http.Client
	out       io.Writer
}

func uploader(command *cobra.Command) *target {
	destination := &target{client: &http.Client{Timeout: 5 * time.Minute}, out: command.OutOrStdout()}
	command.Flags().StringVar(&destination.server, "server", "http://127.0.0.1:8200", "address of the ingest service")
	command.Flags().StringVar(&destination.namespace, "namespace", "", "target namespace; defaults to the caller's personal space")
	command.Flags().StringVar(&destination.channel, "channel", "stable", "channel moved after approval")
	return destination
}

func (t *target) send(ctx context.Context, directory string) error {
	token := os.Getenv(tokenVariable)
	if token == "" {
		return errors.New(tokenVariable + " is not set: export an API key or a bearer token issued by the login service")
	}
	archive, err := clients.Pack(directory)
	if err != nil {
		return err
	}
	query := url.Values{"channel": {t.channel}}
	if t.namespace != "" {
		query.Set("namespace", t.namespace)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(t.server, "/")+"/uploads?"+query.Encode(), bytes.NewReader(archive))
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "application/zip")
	request.Header.Set("Authorization", "Bearer "+token)
	response, err := t.client.Do(request)
	if err != nil {
		return fmt.Errorf("connect to the ingest service: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode >= 300 {
		return fmt.Errorf("upload failed (%d): %w", response.StatusCode, problem.Decode(response))
	}
	var out models.Results
	if err := json.NewDecoder(response.Body).Decode(&out); err != nil {
		return err
	}
	for _, result := range out.Results {
		switch {
		case result.Error != "":
			_, _ = fmt.Fprintf(t.out, "failed     %s: %s\n", result.URI, result.Error)
		case result.Created:
			_, _ = fmt.Fprintf(t.out, "created    %s  %s\n", result.URI, result.Version)
		default:
			_, _ = fmt.Fprintf(t.out, "unchanged  %s  %s (%s)\n", result.URI, result.Version, result.State)
		}
		for _, finding := range result.Findings {
			_, _ = fmt.Fprintf(t.out, "    %s[%s] %s\n", finding.Severity, finding.Field, finding.Message)
		}
	}
	return nil
}
