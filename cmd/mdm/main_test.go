package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jarrodb/ritesh/server/tool"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/zalando/go-keyring"
	"golang.org/x/oauth2"
)

// fakeMDM serves what the CLI needs of mdm: the metadata, an issuer, and
// MCP tools shaped as mdm's are (JSON results, positionals marked, --yes on
// destructive ones). It records the bearer of each MCP request.
type fakeMDM struct {
	srv       *httptest.Server
	mu        sync.Mutex
	bearers   []string
	deleted   []string
	keys      []string
	refreshes int
}

func newFakeMDM(t *testing.T) *fakeMDM {
	t.Helper()
	f := &fakeMDM{}
	reg := tool.NewRegistry()
	tenant := &tool.Schema{Type: "string", Description: "The tenant.", Extra: map[string]any{positionalKey: 1}}
	must(t, tool.RegisterSchema(reg, tool.SchemaTool{
		Name: "list-devices", Summary: "List devices",
		Input: &tool.Schema{Type: "object", Required: []string{"tenant"}, Properties: map[string]*tool.Schema{
			"tenant": tenant,
			"member": {Type: "string", Description: "A member."},
		}},
		Positional: []string{"tenant"},
		Run: func(_ context.Context, _ tool.Call, a tool.Args) (any, error) {
			if a["tenant"] != "acme" {
				return nil, tool.Fail("Not Found: no such tenant")
			}
			return []any{map[string]any{"id": "d1", "name": "Sam's iPad"}}, nil
		},
	}))
	must(t, tool.RegisterSchema(reg, tool.SchemaTool{
		Name: "delete-device", Summary: "Delete a device", Annotations: tool.Annotations{Destructive: true},
		Input: &tool.Schema{Type: "object", Required: []string{"tenant", "device"}, Properties: map[string]*tool.Schema{
			"tenant":          {Type: "string", Extra: map[string]any{positionalKey: 1}},
			"device":          {Type: "string", Extra: map[string]any{positionalKey: 2}},
			"yes":             {Type: "boolean"},
			"idempotency-key": {Type: "string"},
		}},
		Positional: []string{"tenant", "device"},
		Run: func(_ context.Context, _ tool.Call, a tool.Args) (any, error) {
			f.mu.Lock()
			defer f.mu.Unlock()
			f.deleted = append(f.deleted, a["device"].(string))
			k, _ := a["idempotency-key"].(string)
			f.keys = append(f.keys, k)
			return nil, nil
		},
	}))
	ms := tool.MCPServer(reg, &mcp.Implementation{Name: "mdm", Version: "test"}, tool.MCPOptions{})
	h := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return ms }, &mcp.StreamableHTTPOptions{Stateless: true})

	mux := http.NewServeMux()
	mux.HandleFunc(metadataPath, func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"resource": f.srv.URL + "/api/mcp", "authorization_servers": []string{f.srv.URL + "/"},
			"mdm_audience": "https://mdm.test/api", "mdm_cli_client_id": "cli",
		})
	})
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"authorization_endpoint": f.srv.URL + "/authorize", "token_endpoint": f.srv.URL + "/oauth/token"})
	})
	mux.HandleFunc("/oauth/token", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		switch r.Form.Get("grant_type") {
		case "authorization_code":
			if r.Form.Get("code") != "the-code" || r.Form.Get("code_verifier") == "" || r.Form.Get("client_id") != "cli" {
				http.Error(w, `{"error":"invalid_grant"}`, http.StatusBadRequest)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"access_token":"person","token_type":"Bearer","refresh_token":"r1","expires_in":600}`))
		case "refresh_token":
			f.mu.Lock()
			f.refreshes++
			n := f.refreshes
			f.mu.Unlock()
			if r.Form.Get("refresh_token") != "r1" {
				http.Error(w, `{"error":"invalid_grant"}`, http.StatusForbidden)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprintf(w, `{"access_token":"renewed-%d","token_type":"Bearer","refresh_token":"r2","expires_in":600}`, n)
		case "client_credentials":
			if r.Form.Get("audience") != "https://mdm.test/api" {
				http.Error(w, `{"error":"invalid_request"}`, http.StatusBadRequest)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"access_token":"machine","token_type":"Bearer","expires_in":600}`))
		}
	})
	mux.HandleFunc("/api/mcp", func(w http.ResponseWriter, r *http.Request) {
		b := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if b == "" {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		f.mu.Lock()
		f.bearers = append(f.bearers, b)
		f.mu.Unlock()
		h.ServeHTTP(w, r)
	})
	f.srv = httptest.NewServer(mux)
	t.Cleanup(f.srv.Close)
	return f
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// isolate clears the credentials a run would otherwise take from the
// developer's own environment, and keeps sign-ins out of their config.
func isolate(t *testing.T) {
	t.Helper()
	keyring.MockInit()
	for _, k := range []string{"MDM_TOKEN", "MDM_CLIENT_ID", "MDM_CLIENT_SECRET"} {
		t.Setenv(k, "")
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
}

func runCLI(t *testing.T, args ...string) (string, string, int) {
	t.Helper()
	var out, errb bytes.Buffer
	code := run(t.Context(), args, &out, &errb)
	return out.String(), errb.String(), code
}

func TestCommands(t *testing.T) {
	isolate(t)
	f := newFakeMDM(t)
	t.Setenv("MDM_URL", f.srv.URL)
	t.Setenv("MDM_TOKEN", "held")

	tests := []struct {
		name     string
		args     []string
		code     int
		out, err string
	}{
		{"help lists the caller's commands", []string{"help"}, 0, "list-devices", ""},
		{"a positional and a table", []string{"list-devices", "acme"}, 0, "Sam's iPad", ""},
		{"--json prints the API's JSON", []string{"list-devices", "acme", "--json"}, 0, `"name": "Sam's iPad"`, ""},
		{"a refusal is the API's words", []string{"list-devices", "other"}, 1, "", "Not Found"},
		{"the positional is required", []string{"list-devices"}, 2, "", "usage:"},
		{"destructive needs --yes", []string{"delete-device", "acme", "d1"}, 1, "", "--yes"},
		{"with --yes it runs", []string{"delete-device", "acme", "d1", "--yes"}, 0, "", ""},
		{"an unknown command", []string{"nope"}, 2, "", "unknown tool"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, errOut, code := runCLI(t, tt.args...)
			if code != tt.code || !strings.Contains(out, tt.out) || !strings.Contains(errOut, tt.err) {
				t.Fatalf("code %d, stdout %q, stderr %q", code, out, errOut)
			}
		})
	}
	if len(f.deleted) != 1 || f.keys[0] == "" {
		t.Fatalf("deleted %v with keys %v: want one run, with an idempotency key", f.deleted, f.keys)
	}
	for _, b := range f.bearers {
		if b != "held" {
			t.Fatalf("bearer %q, want MDM_TOKEN's", b)
		}
	}
}

func TestClientCredentials(t *testing.T) {
	isolate(t)
	f := newFakeMDM(t)
	t.Setenv("MDM_URL", f.srv.URL)
	t.Setenv("MDM_CLIENT_ID", "acct")
	t.Setenv("MDM_CLIENT_SECRET", "s")
	if _, errOut, code := runCLI(t, "list-devices", "acme"); code != 0 {
		t.Fatalf("code %d: %s", code, errOut)
	}
	if f.bearers[0] != "machine" {
		t.Fatalf("bearer %q, want the client's token", f.bearers[0])
	}
}

func TestLogin(t *testing.T) {
	isolate(t)
	f := newFakeMDM(t)
	t.Setenv("MDM_URL", f.srv.URL)

	if out, _, code := runCLI(t, "help"); code != 0 || !strings.Contains(out, "run mdm login") {
		t.Fatalf("signed out help: code %d, %q", code, out)
	}
	// The browser: Auth0 signs the person in and returns to the loopback.
	openBrowser = func(u string) error {
		au, err := url.Parse(u)
		if err != nil {
			return err
		}
		q := au.Query()
		if q.Get("audience") != "https://mdm.test/api" || q.Get("code_challenge_method") != "S256" || q.Get("organization") != "org_1" {
			t.Errorf("authorize query %v", q)
		}
		go func() {
			resp, err := http.Get(q.Get("redirect_uri") + "?code=the-code&state=" + url.QueryEscape(q.Get("state")))
			if err == nil {
				_ = resp.Body.Close()
			}
		}()
		return nil
	}
	t.Cleanup(func() { openBrowser = nil })
	if _, errOut, code := runCLI(t, "login", "--org", "org_1"); code != 0 {
		t.Fatalf("login: code %d: %s", code, errOut)
	}
	if _, errOut, code := runCLI(t, "list-devices", "acme"); code != 0 {
		t.Fatalf("after login: code %d: %s", code, errOut)
	}
	if f.bearers[len(f.bearers)-1] != "person" {
		t.Fatalf("bearer %q, want the sign-in's", f.bearers[len(f.bearers)-1])
	}
	if out, _, code := runCLI(t, "logout"); code != 0 || !strings.Contains(out, "Signed out") {
		t.Fatalf("logout: %d %q", code, out)
	}
	if _, errOut, code := runCLI(t, "list-devices", "acme"); code != 1 || !strings.Contains(errOut, "mdm login") {
		t.Fatalf("after logout: code %d: %s", code, errOut)
	}
}

func TestRenewalOnceAcrossCommands(t *testing.T) {
	isolate(t)
	// The file store, as on a machine with no keyring: real storage, which
	// the lock orders (go-keyring's in-memory mock is not safe for
	// concurrent use, and the race detector cannot see the lock).
	keyring.MockInitWithError(errors.New("no keyring"))
	f := newFakeMDM(t)
	expired := &oauth2.Token{AccessToken: "old", RefreshToken: "r1", Expiry: time.Now().Add(-time.Minute)}
	must(t, saveToken(f.srv.URL, expired))
	s := &server{URL: f.srv.URL, Issuers: []string{f.srv.URL + "/"}, CLIClient: "cli"}

	// Two commands at once, each from the kept, expired token: the refresh
	// token rotates, so only one may spend it.
	// Both start from it before either renews.
	sources := make([]oauth2.TokenSource, 2)
	for i := range sources {
		ts, err := tokenSource(t.Context(), s)
		must(t, err)
		sources[i] = ts
	}
	var wg sync.WaitGroup
	got := make([]string, 2)
	errs := make([]error, 2)
	for i, ts := range sources {
		wg.Add(1)
		go func() {
			defer wg.Done()
			tok, err := ts.Token()
			if err != nil {
				errs[i] = err
				return
			}
			got[i] = tok.AccessToken
		}()
	}
	wg.Wait()
	for _, err := range errs {
		must(t, err)
	}
	if f.refreshes != 1 || got[0] != got[1] {
		t.Fatalf("%d refreshes, tokens %v: want one renewal, shared", f.refreshes, got)
	}
	kept, err := loadToken(f.srv.URL)
	must(t, err)
	if kept.RefreshToken != "r2" {
		t.Fatalf("kept refresh token %q, want the rotated one", kept.RefreshToken)
	}
}

func TestLogoutWithoutKeyring(t *testing.T) {
	isolate(t)
	keyring.MockInitWithError(errors.New("no keyring"))
	base := "https://mdm.test"
	must(t, saveToken(base, &oauth2.Token{AccessToken: "a", RefreshToken: "r"}))
	if tok, err := loadToken(base); err != nil || tok == nil {
		t.Fatalf("kept in the file: %v %v", tok, err)
	}
	must(t, deleteToken(t.Context(), base))
	if tok, err := loadToken(base); err != nil || tok != nil {
		t.Fatalf("after logout: %v %v", tok, err)
	}
}
