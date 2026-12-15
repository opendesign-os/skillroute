package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/cli/browser"
	"github.com/spf13/cobra"

	"github.com/opendesign-os/skillroute/clients/edge/internal/app"
)

func main() {
	root := &cobra.Command{Use: "edge", Short: "skillroute Edge：开发机上的 stdio MCP 服务，缓存技能、补充上下文信号，路由服务不可用时离线路由", SilenceUsage: true}
	root.AddCommand(serve(), login(), logout(), hook(), install(), uninstall(), doctor())
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := root.ExecuteContext(ctx); err != nil {
		os.Exit(1)
	}
}

func serve() *cobra.Command {
	var path string
	command := &cobra.Command{Use: "serve", Short: "作为 stdio MCP 服务运行，供宿主连接", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			config, err := app.Load(path)
			if err != nil {
				return err
			}
			return app.Run(command.Context(), config, slog.New(slog.NewTextHandler(os.Stderr, nil)))
		}}
	command.Flags().StringVar(&path, "config", app.Path(), "配置文件")
	return command
}

func login() *cobra.Command {
	var path string
	command := &cobra.Command{Use: "login", Short: "用浏览器登录身份提供方，凭据存进系统钥匙串", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			config, err := app.Load(path)
			if err != nil {
				return err
			}
			open := func(url string) error {
				_ = browser.OpenURL(url)
				_, err := fmt.Fprintln(command.ErrOrStderr(), "在浏览器里完成登录；没有自动打开时访问：", url)
				return err
			}
			if err := app.Login(command.Context(), config, open); err != nil {
				return err
			}
			_, err = fmt.Fprintln(command.OutOrStdout(), "已登录 "+config.Server)
			return err
		}}
	command.Flags().StringVar(&path, "config", app.Path(), "配置文件")
	return command
}

func logout() *cobra.Command {
	var path string
	command := &cobra.Command{Use: "logout", Short: "删除系统钥匙串里的凭据", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			config, err := app.Load(path)
			if err != nil {
				return err
			}
			return app.Logout(config)
		}}
	command.Flags().StringVar(&path, "config", app.Path(), "配置文件")
	return command
}

func hook() *cobra.Command {
	var path string
	prompt := &cobra.Command{Use: "prompt", Short: "Claude Code 的 UserPromptSubmit hook：从标准输入读事件，把路由结果作为附加上下文输出；出错或超时时不输出", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			log := slog.New(slog.NewTextHandler(os.Stderr, nil))
			config, err := app.Load(path)
			if err == nil {
				err = app.Hook(command.Context(), config, command.InOrStdin(), command.OutOrStdout(), log)
			}
			if err != nil {
				log.Warn("skillroute hook 没有输出路由结果", "error", err)
			}
			return nil
		}}
	prompt.Flags().StringVar(&path, "config", app.Path(), "配置文件")
	command := &cobra.Command{Use: "hook", Short: "宿主的 hook 命令"}
	command.AddCommand(prompt)
	return command
}

func install() *cobra.Command {
	return &cobra.Command{Use: "install [宿主...]", Short: "把 Edge 登记到宿主（claude-code、codex、cursor、gemini），支持 hook 的宿主一并登记 hook；不指定时登记到本机找得到的宿主",
		RunE: func(command *cobra.Command, args []string) error {
			return app.Install(args, command.OutOrStdout())
		}}
}

func uninstall() *cobra.Command {
	return &cobra.Command{Use: "uninstall [宿主...]", Short: "从宿主移除 Edge 和 hook；不指定时从本机找得到的宿主移除",
		RunE: func(command *cobra.Command, args []string) error {
			return app.Uninstall(args, command.OutOrStdout())
		}}
}

func doctor() *cobra.Command {
	var path string
	command := &cobra.Command{Use: "doctor", Short: "检查配置、凭据、路由服务、令牌，实际启动 Edge，并检查各宿主的登记", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			config, err := app.Load(path)
			if err != nil {
				return err
			}
			return app.Doctor(command.Context(), config, path, command.OutOrStdout())
		}}
	command.Flags().StringVar(&path, "config", app.Path(), "配置文件")
	return command
}
