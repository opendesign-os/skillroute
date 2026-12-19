package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/opendesign-os/skillroute/clients/edge/internal/app"
)

func main() {
	root := &cobra.Command{Use: "edge", Short: "skillroute Edge: a local stdio MCP server with every skillroute tool that caches skills, adds context signals, and routes offline when the router is unreachable", SilenceUsage: true}
	root.PersistentFlags().String("config", app.Path(), "configuration file")
	root.AddCommand(serve(), login(), logout(), hook(), install(), uninstall(), doctor())
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := root.ExecuteContext(ctx); err != nil {
		os.Exit(1)
	}
}

func path(command *cobra.Command) string {
	value, _ := command.Flags().GetString("config")
	return value
}

func load(command *cobra.Command) (app.Config, error) {
	return app.Load(path(command))
}

func serve() *cobra.Command {
	var host string
	command := &cobra.Command{Use: "serve", Short: "Run as a stdio MCP server for a host", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			config, err := load(command)
			if err != nil {
				return err
			}
			return app.Run(command.Context(), config, host)
		}}
	command.Flags().StringVar(&host, "host", "", "host that starts Edge, such as claude-code; used as the harness when the host sends no clientInfo")
	return command
}

func login() *cobra.Command {
	var device, key bool
	command := &cobra.Command{Use: "login", Short: "Log in to the authorization server of the skillroute server and store the credentials", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			config, err := load(command)
			if err != nil {
				return err
			}
			if err := app.Login(command.Context(), config, app.LoginOptions{Device: device, Key: key, Input: command.InOrStdin(), Output: command.ErrOrStderr()}); err != nil {
				return err
			}
			_, err = fmt.Fprintln(command.OutOrStdout(), "Logged in to", config.Server)
			return err
		}}
	command.Flags().BoolVar(&device, "device", false, "use the device authorization flow instead of a local browser; used automatically when no browser opens and the server supports it")
	command.Flags().BoolVar(&key, "key", false, "read a user API key (ak_usr_...) from standard input and store it instead of logging in with OAuth")
	command.MarkFlagsMutuallyExclusive("device", "key")
	return command
}

func logout() *cobra.Command {
	return &cobra.Command{Use: "logout", Short: "Revoke the refresh token and delete the stored credentials", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			config, err := load(command)
			if err != nil {
				return err
			}
			if err := app.Logout(command.Context(), config, command.ErrOrStderr()); err != nil {
				return err
			}
			_, err = fmt.Fprintln(command.OutOrStdout(), "Logged out of", config.Server)
			return err
		}}
}

func hook() *cobra.Command {
	var host string
	prompt := &cobra.Command{Use: "prompt", Short: "Prompt hook (UserPromptSubmit, BeforeAgent): read the event from stdin and print the routing result as additional context; print nothing on error or timeout", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			config, err := load(command)
			if err == nil {
				err = app.Hook(command.Context(), config, host, command.InOrStdin(), command.OutOrStdout())
			}
			if err != nil {
				slog.Warn("skillroute hook produced no routing result", "error", err)
			}
			return nil
		}}
	prompt.Flags().StringVar(&host, "host", "", "host that runs the hook, such as claude-code, codex or gemini")
	command := &cobra.Command{Use: "hook", Short: "Hook commands for hosts"}
	command.AddCommand(prompt)
	return command
}

func install() *cobra.Command {
	return &cobra.Command{Use: "install [host...]", Short: "Register Edge, and its hook where supported, with hosts (claude-code, codex, cursor, gemini); defaults to every host found",
		RunE: func(command *cobra.Command, args []string) error {
			return app.Install(command.Context(), args, command.OutOrStdout())
		}}
}

func uninstall() *cobra.Command {
	return &cobra.Command{Use: "uninstall [host...]", Short: "Remove Edge and its hook from hosts; with no host, remove it from every host found and delete this server's cache",
		RunE: func(command *cobra.Command, args []string) error {
			return app.Uninstall(command.Context(), path(command), args, command.OutOrStdout())
		}}
}

func doctor() *cobra.Command {
	return &cobra.Command{Use: "doctor", Short: "Check the config, credentials, router and token, start Edge, and check each host's registration", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			config, err := load(command)
			if err != nil {
				return err
			}
			return app.Doctor(command.Context(), config, path(command), command.OutOrStdout())
		}}
}
