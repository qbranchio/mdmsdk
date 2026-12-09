---
title: The CLI and MCP
description: Run every API operation you may call from a shell with the mdm CLI, or from an agent over MCP.
---

Every API operation your sign-in may call is a command: in the Developers terminal on enroll.dev, in the `mdm` CLI, and as an MCP tool at `https://enroll.dev/api/mcp`. Each runs as an API request with your own credential, so it can do what the app can do for you, and no more.

## Install

```sh
go install github.com/qbranchio/mdmsdk/cmd/mdm@latest
```

## Sign in

```sh
mdm login
```

The browser opens Auth0's sign-in, asks which organization to use when you belong to several, and asks for your second factor. The CLI keeps the sign-in in the OS keyring and renews it. `mdm login --org <organization>` skips the choice; `mdm logout` forgets it.

A program uses a credential instead of a sign-in:

| Set | For |
|---|---|
| `MDM_CLIENT_ID`, `MDM_CLIENT_SECRET` | An account's API client |
| `MDM_TOKEN` | A token you hold: a delegated token or a tenant API key |
| `MDM_URL` | A server other than `https://enroll.dev` |

## Run commands

```sh
mdm help                                # the commands you may run
mdm get-me
mdm list-devices ext:family-4821
mdm list-devices ext:family-4821 --json | jq -r '.[].name'
mdm create-command --help               # a command's flags
```

A command is the operation's id in kebab case (`listDevices` is `list-devices`). Path parameters come first, in order; query parameters and body fields are flags; `--body` takes the whole body as JSON.

- A change that cannot be undone needs `--yes`. Without it nothing is sent.
- A write the API replays takes `--idempotency-key`; the CLI makes one when you leave it out.
- A refusal exits 1 and prints the API's problem; a usage error exits 2.

## Connect an agent over MCP

The MCP server is `https://enroll.dev/api/mcp` (streamable HTTP). It takes the same bearer tokens as the API: an account client's token, a delegated token, a tenant API key, or a person's sign-in. It lists only the tools the token may run and answers the API's JSON. A request without a token answers 401 naming the resource metadata, `https://enroll.dev/api/.well-known/oauth-protected-resource`.

For an agent host that takes a header:

```json
{
  "mcpServers": {
    "mdm": {
      "type": "http",
      "url": "https://enroll.dev/api/mcp",
      "headers": { "Authorization": "Bearer ${MDM_TOKEN}" }
    }
  }
}
```

The host confirms destructive tools from their annotation; MCP does not ask for `--yes`.
