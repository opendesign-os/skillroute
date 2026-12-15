package clients

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/modelcontextprotocol/go-sdk/oauthex"
	"golang.org/x/oauth2"
)

type Identity struct {
	config   oauth2.Config
	resource string
}

func Discover(ctx context.Context, server, client string, scopes []string) (*Identity, error) {
	resource := strings.TrimSuffix(server, "/")
	meta, err := oauthex.GetProtectedResourceMetadata(ctx, resource+"/.well-known/oauth-protected-resource", resource, http.DefaultClient)
	if err != nil {
		return nil, fmt.Errorf("读取路由服务的身份提供方失败：%w", err)
	}
	if len(meta.AuthorizationServers) == 0 {
		return nil, errors.New("路由服务没有给出身份提供方")
	}
	provider, err := oidc.NewProvider(ctx, meta.AuthorizationServers[0])
	if err != nil {
		return nil, fmt.Errorf("读取身份提供方配置失败：%w", err)
	}
	return &Identity{config: oauth2.Config{ClientID: client, Endpoint: provider.Endpoint(), Scopes: scopes}, resource: resource}, nil
}

func (i *Identity) Login(ctx context.Context, open func(string) error) (*oauth2.Token, error) {
	listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	defer func() { _ = listener.Close() }()
	config := i.config
	config.RedirectURL = "http://" + listener.Addr().String() + "/callback"
	state := random()
	verifier := oauth2.GenerateVerifier()
	codes := make(chan string, 1)
	failures := make(chan error, 1)
	server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		switch {
		case r.URL.Path != "/callback":
			http.NotFound(w, r)
			return
		case query.Get("state") != state:
			failures <- errors.New("登录回调的 state 不匹配")
		case query.Get("error") != "":
			failures <- fmt.Errorf("身份提供方拒绝登录：%s %s", query.Get("error"), query.Get("error_description"))
		default:
			codes <- query.Get("code")
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = fmt.Fprint(w, "<p>登录流程已结束，可以关闭这个页面，回到终端查看结果。</p>")
	})}
	go func() { _ = server.Serve(listener) }()
	defer func() { _ = server.Close() }()
	resource := oauth2.SetAuthURLParam("resource", i.resource)
	if err := open(config.AuthCodeURL(state, oauth2.S256ChallengeOption(verifier), resource)); err != nil {
		return nil, err
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case err := <-failures:
		return nil, err
	case code := <-codes:
		return config.Exchange(ctx, code, oauth2.VerifierOption(verifier), resource)
	}
}

func (i *Identity) Source(ctx context.Context, token *oauth2.Token) oauth2.TokenSource {
	return i.config.TokenSource(ctx, token)
}

func random() string {
	data := make([]byte, 16)
	_, _ = rand.Read(data)
	return hex.EncodeToString(data)
}
