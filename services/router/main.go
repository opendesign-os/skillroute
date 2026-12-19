package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/opendesign-os/skillroute/packages/go/dotenv"
	"github.com/opendesign-os/skillroute/services/router/internal/app"
)

func main() {
	if err := dotenv.Load(); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	root := &cobra.Command{Use: "router", Short: "skillroute router: routing, skill reads, usage feedback and change events", SilenceUsage: true}
	root.AddCommand(serve(), migrate(), contract(), evaluate(), labels())
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := root.ExecuteContext(ctx); err != nil {
		os.Exit(1)
	}
}

func serve() *cobra.Command {
	var path string
	command := &cobra.Command{Use: "serve", Short: "Build the local index and serve the API", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			config, err := app.Load(path)
			if err = errors.Join(err, config.Serving()); err != nil {
				return err
			}
			service, err := app.Open(command.Context(), config)
			if err != nil {
				return err
			}
			defer func() { _ = service.Close() }()
			service.Log.Info("router service started", "address", config.Address(), "skills", service.Services.Router.Size(), "catalog", service.Services.Router.Catalog())
			return service.Serve(command.Context(), config.Address())
		}}
	command.Flags().StringVar(&path, "config", "config.yaml", "configuration file")
	return command
}

func migrate() *cobra.Command {
	var path string
	command := &cobra.Command{Use: "migrate", Short: "Apply the router's database migrations", Args: cobra.NoArgs,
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

func contract() *cobra.Command {
	return &cobra.Command{Use: "openapi", Short: "Print the API contract", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			document, err := app.Contract(command.Context())
			if err != nil {
				return err
			}
			_, err = fmt.Fprintln(command.OutOrStdout(), string(document))
			return err
		}}
}

func evaluate() *cobra.Command {
	var path string
	var dataset app.Dataset
	command := &cobra.Command{Use: "eval", Short: "Replay routing over an evaluation set, compute stage metrics, the release gate and fitted calibration, and record the run; exits non-zero when the gate fails", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			config, err := app.Load(path)
			if err != nil {
				return err
			}
			if dataset.Name == "" {
				dataset.Name = filepath.Base(filepath.Dir(dataset.Tasks))
			}
			result, err := app.Evaluate(command.Context(), config, dataset)
			if err != nil {
				return err
			}
			encoder := json.NewEncoder(command.OutOrStdout())
			encoder.SetIndent("", "  ")
			if err := encoder.Encode(result); err != nil {
				return err
			}
			if !result.Passed {
				return fmt.Errorf("evaluation %d failed the release gate", result.ID)
			}
			return nil
		}}
	command.Flags().StringVar(&path, "config", "config.yaml", "configuration file")
	command.Flags().StringVar(&dataset.Tasks, "tasks", "tasks.jsonl", "evaluation tasks in SkillRouter's tasks.jsonl format")
	command.Flags().StringVar(&dataset.Relevance, "relevance", "relevance.json", "labels in SkillRouter's relevance.json format, plus expected_decision")
	command.Flags().StringVar(&dataset.Name, "dataset", "", "evaluation set name; the gate compares against the last passing run of the same set; defaults to the directory of tasks")
	return command
}

func labels() *cobra.Command {
	var path, out string
	var days int
	command := &cobra.Command{Use: "labels", Short: "Export production labels in evaluation set format: used skills are positives, recommended but unused ones are weak negatives; review them before adding to an evaluation set", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			database, err := app.Database(path)
			if err != nil {
				return err
			}
			count, err := app.Labels(command.Context(), database, days, out)
			if err != nil {
				return err
			}
			_, err = fmt.Fprintln(command.OutOrStdout(), "exported", count, "tasks to", out)
			return err
		}}
	command.Flags().StringVar(&path, "config", "config.yaml", "configuration file")
	command.Flags().StringVar(&out, "out", "labels", "output directory for tasks.jsonl and relevance.json")
	command.Flags().IntVar(&days, "days", 30, "days of route records to export, up to the retention period")
	return command
}
