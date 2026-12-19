package clients

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/oauthex"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"golang.org/x/oauth2"
)

const metadataLimit = 1 << 20

var ErrDevice = errors.New("the authorization server does not support device authorization")

type IdentityOptions struct {
	Server   string
	Resource string
	Client   string
	Scopes   []string
}

type Identity struct {
	config     oauth2.Config
	resource   string
	issuer     string
	revocation string
	client     *http.Client
}

func Discover(ctx context.Context, options IdentityOptions) (*Identity, error) {
	client := &http.Client{Timeout: 30 * time.Second, Transport: otelhttp.NewTransport(nil)}
	resource := options.Resource
	address, err := url.Parse(resource)
	if err != nil {
		return nil, err
	}
	protected, err := oauthex.GetProtectedResourceMetadata(ctx, address.Scheme+"://"+address.Host+"/.well-known/oauth-protected-resource"+address.Path, resource, client)
	if err != nil {
		return nil, fmt.Errorf("read the authorization server of %s: %w", resource, err)
	}
	if len(protected.AuthorizationServers) == 0 {
		return nil, fmt.Errorf("%s names no authorization server", resource)
	}
	issuer := protected.AuthorizationServers[0]
	recorder := &recorder{base: client.Transport}
	metadata, err := auth.GetAuthServerMetadata(ctx, issuer, &http.Client{Timeout: client.Timeout, Transport: recorder})
	switch {
	case err != nil:
		return nil, fmt.Errorf("read the authorization server metadata: %w", err)
	case metadata == nil:
		return nil, fmt.Errorf("%s publishes no authorization server metadata", issuer)
	case recorder.device != "" && !secure(recorder.device):
		return nil, fmt.Errorf("device_authorization_endpoint %q does not use HTTPS or a loopback address", recorder.device)
	}
	endpoint := oauth2.Endpoint{AuthURL: metadata.AuthorizationEndpoint, TokenURL: metadata.TokenEndpoint, DeviceAuthURL: recorder.device}
	return &Identity{config: oauth2.Config{ClientID: options.Client, Endpoint: endpoint, Scopes: options.Scopes}, resource: resource, issuer: metadata.Issuer, revocation: metadata.RevocationEndpoint, client: client}, nil
}

func (i *Identity) Issuer() string {
	return i.issuer
}

func (i *Identity) DeviceFlow() bool {
	return i.config.Endpoint.DeviceAuthURL != ""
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
	type result struct {
		code string
		err  error
	}
	results := make(chan result, 1)
	server := &http.Server{ReadHeaderTimeout: 10 * time.Second, Handler: http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/callback" {
			http.NotFound(writer, request)
			return
		}
		query := request.URL.Query()
		var outcome result
		switch {
		case query.Get("state") != state:
			outcome.err = errors.New("the login callback carried an unexpected state")
		case query.Get("error") != "":
			outcome.err = fmt.Errorf("the authorization server denied the login: %s %s", query.Get("error"), query.Get("error_description"))
		default:
			outcome.code = query.Get("code")
		}
		select {
		case results <- outcome:
		default:
		}
		writer.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = fmt.Fprint(writer, "<p>Login finished. You can close this page and return to the terminal.</p>")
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
	case outcome := <-results:
		if outcome.err != nil {
			return nil, outcome.err
		}
		return config.Exchange(i.context(ctx), outcome.code, oauth2.VerifierOption(verifier), resource)
	}
}

func (i *Identity) Device(ctx context.Context, show func(*oauth2.DeviceAuthResponse) error) (*oauth2.Token, error) {
	if !i.DeviceFlow() {
		return nil, ErrDevice
	}
	ctx = i.context(ctx)
	resource := oauth2.SetAuthURLParam("resource", i.resource)
	response, err := i.config.DeviceAuth(ctx, resource)
	if err != nil {
		return nil, err
	}
	if err := show(response); err != nil {
		return nil, err
	}
	return i.config.DeviceAccessToken(ctx, response, resource)
}

func (i *Identity) Refresh(ctx context.Context, token string) (*oauth2.Token, error) {
	return i.config.TokenSource(i.context(ctx), &oauth2.Token{RefreshToken: token}).Token()
}

func (i *Identity) Revoke(ctx context.Context, token *oauth2.Token) error {
	if i.revocation == "" {
		return errors.New("the authorization server has no revocation endpoint")
	}
	value, hint := token.RefreshToken, "refresh_token"
	if value == "" {
		value, hint = token.AccessToken, "access_token"
	}
	form := url.Values{"token": {value}, "token_type_hint": {hint}, "client_id": {i.config.ClientID}}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, i.revocation, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response, err := i.client.Do(request)
	if err != nil {
		return err
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("the revocation endpoint returned %s", response.Status)
	}
	return nil
}

func (i *Identity) context(ctx context.Context) context.Context {
	return context.WithValue(ctx, oauth2.HTTPClient, i.client)
}

func random() string {
	data := make([]byte, 16)
	_, _ = rand.Read(data)
	return hex.EncodeToString(data)
}

type recorder struct {
	base   http.RoundTripper
	device string
}

func (r *recorder) RoundTrip(request *http.Request) (*http.Response, error) {
	response, err := r.base.RoundTrip(request)
	if err != nil || response.StatusCode != http.StatusOK {
		return response, err
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, metadataLimit))
	_ = response.Body.Close()
	if err != nil {
		return nil, err
	}
	var document struct {
		Device string `json:"device_authorization_endpoint"`
	}
	if json.Unmarshal(data, &document) == nil {
		r.device = document.Device
	}
	response.Body = io.NopCloser(bytes.NewReader(data))
	return response, nil
}

func secure(endpoint string) bool {
	parsed, err := url.Parse(endpoint)
	if err != nil {
		return false
	}
	host := parsed.Hostname()
	address, err := netip.ParseAddr(host)
	return parsed.Scheme == "https" || parsed.Scheme == "http" && (strings.EqualFold(host, "localhost") || err == nil && address.IsLoopback())
}
