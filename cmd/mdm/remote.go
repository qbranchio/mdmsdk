package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"

	"github.com/google/uuid"
	"github.com/jarrodb/ritesh/server/tool"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"golang.org/x/oauth2"
)

// The flags mdm's tools carry for the terminal and the CLI.
const (
	positionalKey = "x-positional"
	yesFlag       = "yes"
	idemFlag      = "idempotency-key"
)

// connect opens an MCP session to the server as this run's caller.
func connect(ctx context.Context, s *server, ts oauth2.TokenSource) (*mcp.ClientSession, error) {
	hc := &http.Client{Transport: &oauth2.Transport{Source: ts, Base: agent{http.DefaultTransport}}}
	c := mcp.NewClient(&mcp.Implementation{Name: "mdm-cli", Version: version()}, nil)
	cs, err := c.Connect(ctx, &mcp.StreamableClientTransport{Endpoint: s.MCP, HTTPClient: hc, MaxRetries: -1}, nil)
	if err != nil {
		var re *oauth2.RetrieveError
		switch {
		case errors.As(err, &re), strings.Contains(err.Error(), "Unauthorized"):
			return nil, fmt.Errorf("%s refused the sign-in: run mdm login", s.URL)
		case strings.Contains(err.Error(), "Forbidden"):
			return nil, fmt.Errorf("%s does not take this sign-in from the CLI", s.URL)
		}
		return nil, err
	}
	return cs, nil
}

// agent names the CLI on every request.
type agent struct{ base http.RoundTripper }

func (a agent) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("User-Agent", userAgent())
	return a.base.RoundTrip(r)
}

// registry makes each tool the server lists for this caller a command:
// its flags come from its input schema, and a run is an MCP call.
func registry(ctx context.Context, cs *mcp.ClientSession) (*tool.Registry, error) {
	r := tool.NewRegistry()
	for t, err := range cs.Tools(ctx, nil) {
		if err != nil {
			return nil, err
		}
		in, positional, err := inputOf(t.InputSchema)
		if err != nil {
			continue // a tool with no argv form is for agents only
		}
		destructive := t.Annotations != nil && t.Annotations.DestructiveHint != nil && *t.Annotations.DestructiveHint
		_, keyed := in.Properties[idemFlag]
		name := t.Name
		summary, description := t.Description, ""
		if first, rest, ok := strings.Cut(t.Description, "\n"); ok {
			summary, description = first, strings.TrimSpace(rest)
		}
		err = tool.RegisterSchema(r, tool.SchemaTool{
			Name:        name,
			Summary:     summary,
			Description: description,
			Annotations: tool.Annotations{Destructive: destructive},
			Input:       in,
			Positional:  positional,
			Run: func(ctx context.Context, c tool.Call, args tool.Args) (any, error) {
				if destructive && args[yesFlag] != true {
					return nil, tool.Fail("%s cannot be undone; run it again with --yes to go ahead", name)
				}
				if keyed {
					if _, ok := args[idemFlag]; !ok {
						args[idemFlag] = uuid.NewString()
					}
				}
				return call(ctx, cs, name, args)
			},
			Text: renderText,
		})
		if err != nil {
			continue
		}
	}
	return r, nil
}

// inputOf reads a tool's input schema and its positionals, which mdm marks
// with their place (MCP has none of its own).
func inputOf(schema any) (*tool.Schema, []string, error) {
	b, err := json.Marshal(schema)
	if err != nil {
		return nil, nil, err
	}
	var s tool.Schema
	if err := json.Unmarshal(b, &s); err != nil {
		return nil, nil, err
	}
	if s.Type != "object" {
		return nil, nil, errors.New("the input is not an object")
	}
	type pos struct {
		name string
		at   float64
	}
	var ps []pos
	for name, p := range s.Properties {
		if at, ok := p.Extra[positionalKey].(float64); ok {
			ps = append(ps, pos{name, at})
			delete(p.Extra, positionalKey)
		}
	}
	sort.Slice(ps, func(i, j int) bool { return ps[i].at < ps[j].at })
	names := make([]string, len(ps))
	for i, p := range ps {
		names[i] = p.name
	}
	return &s, names, nil
}

// call runs a tool on the server. mdm answers the API's JSON; a refusal is
// the run's failure, with the API's own words.
func call(ctx context.Context, cs *mcp.ClientSession, name string, args tool.Args) (any, error) {
	res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: map[string]any(args)})
	if err != nil {
		return nil, err
	}
	var text strings.Builder
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			text.WriteString(tc.Text)
		}
	}
	if res.IsError {
		return nil, tool.Fail("%s", strings.TrimSpace(text.String()))
	}
	if res.StructuredContent != nil {
		return res.StructuredContent, nil
	}
	body := strings.TrimSpace(text.String())
	if body == "" {
		return nil, nil
	}
	d := json.NewDecoder(strings.NewReader(body))
	d.UseNumber()
	var v any
	if err := d.Decode(&v); err != nil {
		return body, nil
	}
	return v, nil
}
