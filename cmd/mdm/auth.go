package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/pkg/browser"
	"github.com/zalando/go-keyring"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/clientcredentials"
)

// defaultServer is mdm's production address; MDM_URL names another.
const defaultServer = "https://enroll.dev"

// metadataPath is the MCP resource's metadata (RFC 9728) on the server: the
// MCP endpoint, the token issuer, and how the CLI signs in.
const metadataPath = "/api/.well-known/oauth-protected-resource"

// loginPorts are the loopback ports the CLI's Auth0 client accepts as
// redirects. The first free one is used.
var loginPorts = []int{47615, 47616, 47617}

// openBrowser shows the sign-in page; tests replace it.
var openBrowser = browser.OpenURL

// loginWait bounds how long login waits for the browser.
const loginWait = 5 * time.Minute

// keyringService names the CLI's entries in the OS keyring.
const keyringService = "mdm"

func serverURL() string {
	if u := strings.TrimRight(os.Getenv("MDM_URL"), "/"); u != "" {
		return u
	}
	return defaultServer
}

// server is what the CLI learns from an mdm server's metadata.
type server struct {
	URL       string
	MCP       string   `json:"resource"`
	Issuers   []string `json:"authorization_servers"`
	Audience  string   `json:"mdm_audience"`
	CLIClient string   `json:"mdm_cli_client_id"`
}

func (s *server) issuer() string {
	if len(s.Issuers) == 0 {
		return ""
	}
	return s.Issuers[0]
}

func discover(ctx context.Context, base string) (*server, error) {
	var s server
	if err := getJSON(ctx, base+metadataPath, &s); err != nil {
		return nil, fmt.Errorf("%s does not answer as an mdm server: %w", base, err)
	}
	if s.MCP == "" || s.issuer() == "" {
		return nil, fmt.Errorf("%s does not name its MCP endpoint and issuer", base)
	}
	s.URL = base
	return &s, nil
}

// endpoint reads the issuer's OpenID configuration.
func endpoint(ctx context.Context, issuer string) (oauth2.Endpoint, error) {
	var c struct {
		Auth  string `json:"authorization_endpoint"`
		Token string `json:"token_endpoint"`
	}
	if err := getJSON(ctx, strings.TrimRight(issuer, "/")+"/.well-known/openid-configuration", &c); err != nil {
		return oauth2.Endpoint{}, fmt.Errorf("the issuer %s: %w", issuer, err)
	}
	return oauth2.Endpoint{AuthURL: c.Auth, TokenURL: c.Token, AuthStyle: oauth2.AuthStyleInParams}, nil
}

func getJSON(ctx context.Context, url string, v any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", userAgent())
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s answered %s", url, resp.Status)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(v)
}

// tokenSource is how this run authenticates, in order: MDM_TOKEN (a token
// held already: a delegated token or a tenant API key), MDM_CLIENT_ID and
// MDM_CLIENT_SECRET (an account's API client), else the person's sign-in
// from `mdm login`.
func tokenSource(ctx context.Context, s *server) (oauth2.TokenSource, error) {
	if t := os.Getenv("MDM_TOKEN"); t != "" {
		return oauth2.StaticTokenSource(&oauth2.Token{AccessToken: t, TokenType: "Bearer"}), nil
	}
	if id, secret := os.Getenv("MDM_CLIENT_ID"), os.Getenv("MDM_CLIENT_SECRET"); id != "" || secret != "" {
		if id == "" || secret == "" {
			return nil, errors.New("set both MDM_CLIENT_ID and MDM_CLIENT_SECRET")
		}
		ep, err := endpoint(ctx, s.issuer())
		if err != nil {
			return nil, err
		}
		cc := clientcredentials.Config{ClientID: id, ClientSecret: secret, TokenURL: ep.TokenURL,
			EndpointParams: map[string][]string{"audience": {s.Audience}}, AuthStyle: oauth2.AuthStyleInParams}
		return cc.TokenSource(ctx), nil
	}
	tok, err := loadToken(s.URL)
	if err != nil {
		return nil, err
	}
	if tok == nil {
		return nil, errNotSignedIn
	}
	ep, err := endpoint(ctx, s.issuer())
	if err != nil {
		return nil, err
	}
	conf := &oauth2.Config{ClientID: s.CLIClient, Endpoint: ep}
	return &savingSource{base: s.URL, src: conf.TokenSource(ctx, tok), last: tok.AccessToken}, nil
}

var errNotSignedIn = errors.New("not signed in: run mdm login")

// savingSource keeps a refreshed token, so the next run starts from it: the
// refresh token rotates on every use.
type savingSource struct {
	base string
	src  oauth2.TokenSource
	last string
}

func (s *savingSource) Token() (*oauth2.Token, error) {
	t, err := s.src.Token()
	if err != nil {
		var re *oauth2.RetrieveError
		if errors.As(err, &re) {
			return nil, fmt.Errorf("your sign-in has ended: run mdm login (%s)", re.ErrorCode)
		}
		return nil, err
	}
	if t.AccessToken != s.last {
		s.last = t.AccessToken
		if err := saveToken(s.base, t); err != nil {
			return nil, err
		}
	}
	return t, nil
}

// login signs the person in through the browser (authorization code with
// PKCE, redirected to a loopback port) and keeps the tokens.
func login(ctx context.Context, s *server, org string, out io.Writer) error {
	if s.CLIClient == "" {
		return fmt.Errorf("%s does not offer CLI sign-in", s.URL)
	}
	ep, err := endpoint(ctx, s.issuer())
	if err != nil {
		return err
	}
	ln, port, err := listenLoopback()
	if err != nil {
		return err
	}
	defer func() { _ = ln.Close() }()
	conf := &oauth2.Config{
		ClientID:    s.CLIClient,
		Endpoint:    ep,
		RedirectURL: fmt.Sprintf("http://127.0.0.1:%d/callback", port),
		Scopes:      []string{"openid", "profile", "email", "offline_access"},
	}
	state := randomString()
	verifier := oauth2.GenerateVerifier()
	opts := []oauth2.AuthCodeOption{oauth2.S256ChallengeOption(verifier), oauth2.SetAuthURLParam("audience", s.Audience)}
	if org != "" {
		opts = append(opts, oauth2.SetAuthURLParam("organization", org))
	}
	authURL := conf.AuthCodeURL(state, opts...)

	type result struct {
		code string
		err  error
	}
	got := make(chan result, 1)
	srv := &http.Server{ReadHeaderTimeout: 10 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/callback" {
			http.NotFound(w, r)
			return
		}
		q := r.URL.Query()
		var res result
		switch {
		case q.Get("state") != state:
			res.err = errors.New("the sign-in answered for another request")
		case q.Get("error") != "":
			res.err = fmt.Errorf("sign-in failed: %s", firstNonEmpty(q.Get("error_description"), q.Get("error")))
		default:
			res.code = q.Get("code")
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		if res.err != nil {
			_, _ = fmt.Fprintf(w, "%v\n", res.err)
		} else {
			_, _ = io.WriteString(w, "Signed in to mdm. You can close this tab.\n")
		}
		select {
		case got <- res:
		default:
		}
	})}
	go func() { _ = srv.Serve(ln) }()
	defer func() { _ = srv.Close() }()

	_, _ = fmt.Fprintf(out, "Opening your browser to sign in. If it does not open, visit:\n\n  %s\n\n", authURL)
	_ = openBrowser(authURL)

	ctx, cancel := context.WithTimeout(ctx, loginWait)
	defer cancel()
	var res result
	select {
	case res = <-got:
	case <-ctx.Done():
		return errors.New("no sign-in arrived; run mdm login again")
	}
	if res.err != nil {
		return res.err
	}
	tok, err := conf.Exchange(ctx, res.code, oauth2.VerifierOption(verifier))
	if err != nil {
		return fmt.Errorf("sign-in failed: %w", err)
	}
	return saveToken(s.URL, tok)
}

func listenLoopback() (net.Listener, int, error) {
	var lastErr error
	for _, p := range loginPorts {
		ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", p))
		if err == nil {
			return ln, p, nil
		}
		lastErr = err
	}
	return nil, 0, fmt.Errorf("ports %v are in use: %w", loginPorts, lastErr)
}

func randomString() string {
	b := make([]byte, 24)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func firstNonEmpty(s ...string) string {
	for _, v := range s {
		if v != "" {
			return v
		}
	}
	return ""
}

// Tokens are kept in the OS keyring, one entry per server. Where there is
// no keyring (a headless Linux), in a file only the user can read.

func saveToken(base string, t *oauth2.Token) error {
	b, err := json.Marshal(t)
	if err != nil {
		return err
	}
	if err := keyring.Set(keyringService, base, string(b)); err == nil {
		_ = os.Remove(tokenFile(base))
		return nil
	}
	f := tokenFile(base)
	if err := os.MkdirAll(filepath.Dir(f), 0o700); err != nil {
		return err
	}
	return os.WriteFile(f, b, 0o600)
}

func loadToken(base string) (*oauth2.Token, error) {
	s, err := keyring.Get(keyringService, base)
	b := []byte(s)
	if err != nil {
		b, err = os.ReadFile(tokenFile(base))
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
	}
	var t oauth2.Token
	if err := json.Unmarshal(b, &t); err != nil {
		return nil, fmt.Errorf("the kept sign-in is unreadable: run mdm login (%w)", err)
	}
	return &t, nil
}

func deleteToken(base string) {
	_ = keyring.Delete(keyringService, base)
	_ = os.Remove(tokenFile(base))
}

func tokenFile(base string) string {
	dir, err := os.UserConfigDir()
	if err != nil {
		home, _ := os.UserHomeDir()
		dir = filepath.Join(home, ".config")
	}
	name := strings.NewReplacer("://", "_", "/", "_", ":", "_").Replace(base)
	return filepath.Join(dir, "mdm", "tokens", name+".json")
}
