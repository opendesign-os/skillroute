package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/opendesign-os/skillroute/packages/go/rest"
	"github.com/opendesign-os/skillroute/services/ingest/internal/app"
	"github.com/opendesign-os/skillroute/services/ingest/internal/clients"
	"github.com/opendesign-os/skillroute/services/ingest/internal/models"
)

func main() {
	root := &cobra.Command{Use: "ingest", Short: "skillroute 入库服务", SilenceUsage: true}
	root.AddCommand(serve(), upload("import", "把本地目录做成快照，上传到入库服务"), upload("watch", "上传后持续监视目录，变化时上传新快照"), contract())
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := root.ExecuteContext(ctx); err != nil {
		os.Exit(1)
	}
}

func serve() *cobra.Command {
	var path string
	command := &cobra.Command{Use: "serve", Short: "启动管理接口和后台任务", Args: cobra.NoArgs,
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
			log.Info("入库服务已启动", "address", config.Listen)
			return service.Serve(command.Context(), config.Listen)
		}}
	command.Flags().StringVar(&path, "config", "ingest.yaml", "配置文件")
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

type target struct {
	server    string
	token     string
	namespace string
	channel   string
}

func upload(name, summary string) *cobra.Command {
	var t target
	command := &cobra.Command{Use: name + " <目录>", Short: summary, Args: cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, args []string) error {
			ctx, dir := command.Context(), args[0]
			if err := t.send(ctx, dir); err != nil {
				return err
			}
			if name != "watch" {
				return nil
			}
			fmt.Printf("正在监视 %s，按 Ctrl+C 退出\n", dir)
			return clients.Watch(ctx, dir, time.Second, func() {
				if err := t.send(ctx, dir); err != nil {
					fmt.Fprintln(os.Stderr, err)
				}
			})
		}}
	command.Flags().StringVar(&t.server, "server", "http://127.0.0.1:8200", "入库服务地址")
	command.Flags().StringVar(&t.token, "token", "", "身份提供方签发的 Bearer 令牌")
	_ = command.MarkFlagRequired("token")
	command.Flags().StringVar(&t.namespace, "namespace", "", "目标命名空间，默认是调用方自己的命名空间")
	command.Flags().StringVar(&t.channel, "channel", "stable", "审核通过后移动的通道")
	return command
}

func (t target) send(ctx context.Context, dir string) error {
	archive, err := clients.Pack(dir)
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
	request.Header.Set("Authorization", "Bearer "+t.token)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return fmt.Errorf("连接入库服务失败：%w", err)
	}
	defer response.Body.Close()
	if response.StatusCode >= 300 {
		var problem rest.ErrorModel
		_ = json.NewDecoder(response.Body).Decode(&problem)
		return fmt.Errorf("上传失败（%d）：%s", response.StatusCode, problem.Detail)
	}
	var out models.Results
	if err := json.NewDecoder(response.Body).Decode(&out); err != nil {
		return err
	}
	for _, o := range out.Results {
		switch {
		case o.Error != "":
			fmt.Printf("失败  %s：%s\n", o.URI, o.Error)
		case o.Created:
			fmt.Printf("新版本  %s  %s\n", o.URI, o.Version)
		default:
			fmt.Printf("未变化  %s  %s（%s）\n", o.URI, o.Version, o.State)
		}
		for _, f := range o.Findings {
			fmt.Printf("    %s[%s] %s\n", f.Severity, f.Field, f.Message)
		}
	}
	return nil
}
