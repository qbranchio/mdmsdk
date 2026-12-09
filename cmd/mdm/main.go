// Command mdm runs the mdm API from a shell, as you: every operation your
// sign-in may call is a command, as in the Developers terminal.
//
//	mdm login                  sign in through the browser
//	mdm help                   the commands you may run
//	mdm list-devices <tenant>  a command; --help for its flags, --json for JSON
//	mdm logout
//
// It is an MCP client of the server's /api/mcp: the server lists the tools
// the caller may run, and each tool's input schema makes its flags. MDM_URL
// names a server other than https://enroll.dev. MDM_TOKEN (a token you hold)
// or MDM_CLIENT_ID and MDM_CLIENT_SECRET (an account's API client) take the
// place of a sign-in.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"runtime/debug"

	"github.com/jarrodb/ritesh/server/tool"
	"golang.org/x/term"

	"github.com/qbranchio/mdmsdk"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	code := run(ctx, os.Args[1:], os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}

const usage = `usage: mdm <command> [arguments] [--json]

  login [--org <organization>]  sign in through the browser
  logout                        forget the sign-in
  help                          the commands your sign-in may run
  version                       the CLI's version

Every other command is an API operation, run as you: mdm <command> --help
lists its flags. MDM_URL names a server other than https://enroll.dev.
`

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	base := serverURL()
	if len(args) > 0 {
		switch args[0] {
		case "version", "--version":
			_, _ = fmt.Fprintln(stdout, "mdm", version())
			return 0
		case "logout":
			if err := deleteToken(ctx, base); err != nil {
				_, _ = fmt.Fprintln(stderr, "mdm logout:", err)
				return 1
			}
			_, _ = fmt.Fprintln(stdout, "Signed out of", base)
			return 0
		case "login":
			fs := flag.NewFlagSet("login", flag.ContinueOnError)
			fs.SetOutput(stderr)
			org := fs.String("org", "", "the organization to sign in to (its id or name); asked after sign-in when left out")
			if err := fs.Parse(args[1:]); err != nil {
				return 2
			}
			s, err := discover(ctx, base)
			if err == nil {
				err = login(ctx, s, *org, stderr)
			}
			if err != nil {
				_, _ = fmt.Fprintln(stderr, "mdm login:", err)
				return 1
			}
			_, _ = fmt.Fprintln(stdout, "Signed in to", base+". Try: mdm get-me")
			return 0
		}
	}
	listing := len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h"

	s, err := discover(ctx, base)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "mdm:", err)
		return 1
	}
	ts, err := tokenSource(ctx, s)
	if errors.Is(err, errNotSignedIn) && listing {
		_, _ = io.WriteString(stdout, usage)
		_, _ = fmt.Fprintln(stdout, "\nNot signed in: run mdm login to see your commands.")
		return 0
	}
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "mdm:", err)
		return 1
	}
	cs, err := connect(ctx, s, ts)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "mdm:", err)
		return 1
	}
	defer func() { _ = cs.Close() }()
	reg, err := registry(ctx, cs)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "mdm:", err)
		return 1
	}
	if listing {
		_, _ = io.WriteString(stdout, usage)
		_, _ = fmt.Fprintln(stdout, "\nYour commands:")
		return tool.CLI(ctx, reg, nil, tool.IO{Stdout: stdout, Stderr: stderr})
	}
	return tool.CLI(ctx, reg, args, tool.IO{Stdout: stdout, Stderr: stderr, Color: isTerminal(stdout)})
}

func isTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	return ok && term.IsTerminal(int(f.Fd()))
}

// version is the module's version when installed with go install, else the
// SDK's.
func version() string {
	if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
		return bi.Main.Version
	}
	return mdmsdk.Version
}

func userAgent() string { return "mdm-cli/" + version() }
