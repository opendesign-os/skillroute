package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/cli/browser"
	"github.com/spf13/cobra"

	"github.com/opendesign-os/skillroute/apps/router/internal/app"
)

func main() {
	root := &cobra.Command{Use: "router", Short: "skillroute 路由服务：路由、技能读取、使用反馈和变更事件；edge 是开发机上的另一种角色", SilenceUsage: true}
	root.AddCommand(serve(), contract(), evaluate(), labels(), edge(), login(), logout(), hook(), install(), uninstall(), doctor())
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := root.ExecuteContext(ctx); err != nil {
		os.Exit(1)
	}
}

func serve() *cobra.Command {
	var path string
	command := &cobra.Command{Use: "serve", Short: "建本地索引并启动接口", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			config, err := app.Load(path)
			if err != nil {
				return err
			}
			log := slog.New(slog.NewTextHandler(os.Stderr, nil))
			service, err := app.Open(command.Context(), config, log)
			if err != nil {
				return err
			}
			defer func() { _ = service.Close() }()
			log.Info("路由服务已启动", "address", config.Listen, "skills", service.Services.Router.Size(), "catalog", service.Services.Router.Catalog())
			return service.Serve(command.Context(), config.Listen)
		}}
	command.Flags().StringVar(&path, "config", "router.yaml", "配置文件")
	return command
}

func contract() *cobra.Command {
	return &cobra.Command{Use: "openapi", Short: "输出接口契约", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			spec, err := app.Contract()
			if err != nil {
				return err
			}
			_, err = fmt.Fprintln(command.OutOrStdout(), string(spec))
			return err
		}}
}

func edge() *cobra.Command {
	var path string
	command := &cobra.Command{Use: "edge", Short: "Edge：在开发机上作为 stdio MCP 服务运行，供宿主连接", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			config, err := app.LoadEdge(path)
			if err != nil {
				return err
			}
			return app.RunEdge(command.Context(), config, slog.New(slog.NewTextHandler(os.Stderr, nil)))
		}}
	command.Flags().StringVar(&path, "config", app.EdgePath(), "Edge 的配置文件")
	return command
}

func login() *cobra.Command {
	var path string
	command := &cobra.Command{Use: "login", Short: "Edge 用浏览器登录身份提供方，凭据存进系统钥匙串", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			config, err := app.LoadEdge(path)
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
	command.Flags().StringVar(&path, "config", app.EdgePath(), "Edge 的配置文件")
	return command
}

func logout() *cobra.Command {
	var path string
	command := &cobra.Command{Use: "logout", Short: "删除系统钥匙串里 Edge 的凭据", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			config, err := app.LoadEdge(path)
			if err != nil {
				return err
			}
			return app.Logout(config)
		}}
	command.Flags().StringVar(&path, "config", app.EdgePath(), "Edge 的配置文件")
	return command
}

func hook() *cobra.Command {
	var path string
	prompt := &cobra.Command{Use: "prompt", Short: "Claude Code 的 UserPromptSubmit hook：从标准输入读事件，把路由结果作为附加上下文输出；出错或超时时不输出", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			log := slog.New(slog.NewTextHandler(os.Stderr, nil))
			config, err := app.LoadEdge(path)
			if err == nil {
				err = app.Hook(command.Context(), config, command.InOrStdin(), command.OutOrStdout(), log)
			}
			if err != nil {
				log.Warn("skillroute hook 没有输出路由结果", "error", err)
			}
			return nil
		}}
	prompt.Flags().StringVar(&path, "config", app.EdgePath(), "Edge 的配置文件")
	command := &cobra.Command{Use: "hook", Short: "宿主的 hook 命令"}
	command.AddCommand(prompt)
	return command
}

func evaluate() *cobra.Command {
	var path, tasks, relevance, dataset string
	command := &cobra.Command{Use: "eval", Short: "用评测集回放路由，算出各阶段指标、门禁结论和拟合的校准参数，写进运行记录；门禁不通过时退出码非 0", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			config, err := app.Load(path)
			if err != nil {
				return err
			}
			if dataset == "" {
				dataset = filepath.Base(filepath.Dir(tasks))
			}
			result, err := app.Evaluate(command.Context(), config, tasks, relevance, dataset, slog.New(slog.NewTextHandler(os.Stderr, nil)))
			if err != nil {
				return err
			}
			encoder := json.NewEncoder(command.OutOrStdout())
			encoder.SetIndent("", "  ")
			if err := encoder.Encode(result); err != nil {
				return err
			}
			if !result.Passed {
				return fmt.Errorf("评测 %d 没有通过上线门禁", result.ID)
			}
			return nil
		}}
	command.Flags().StringVar(&path, "config", "router.yaml", "配置文件")
	command.Flags().StringVar(&tasks, "tasks", "tasks.jsonl", "评测任务，SkillRouter 的 tasks.jsonl 格式")
	command.Flags().StringVar(&relevance, "relevance", "relevance.json", "标注，SkillRouter 的 relevance.json 格式，另加 expected_decision")
	command.Flags().StringVar(&dataset, "dataset", "", "评测集名称，门禁和同名评测集上一次通过的评测比较；默认是 tasks 所在目录的名字")
	return command
}

func labels() *cobra.Command {
	var path, out string
	var days int
	command := &cobra.Command{Use: "labels", Short: "把线上标签导出成评测集格式：用过的技能是正例，推荐了却没用的是弱负例；人工复核后补进评测集", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			config, err := app.Load(path)
			if err != nil {
				return err
			}
			count, err := app.Labels(command.Context(), config, days, out, slog.New(slog.NewTextHandler(os.Stderr, nil)))
			if err != nil {
				return err
			}
			_, err = fmt.Fprintln(command.OutOrStdout(), "导出", count, "条任务到", out)
			return err
		}}
	command.Flags().StringVar(&path, "config", "router.yaml", "配置文件")
	command.Flags().StringVar(&out, "out", "labels", "输出目录，写 tasks.jsonl 和 relevance.json")
	command.Flags().IntVar(&days, "days", 30, "导出最近多少天的路由记录，不超过保留期")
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
	command := &cobra.Command{Use: "doctor", Short: "检查 Edge 的配置、凭据、路由服务、令牌，实际启动 Edge，并检查各宿主的登记", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			config, err := app.LoadEdge(path)
			if err != nil {
				return err
			}
			return app.Doctor(command.Context(), config, path, command.OutOrStdout())
		}}
	command.Flags().StringVar(&path, "config", app.EdgePath(), "Edge 的配置文件")
	return command
}
