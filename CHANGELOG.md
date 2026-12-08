# Changelog

## 0.2.0

The contract from mdm v0.7.16.

- `Unenroll` command: removes the device's enrollment profile, and with it everything mdm installed.
- `devices.getRecoveryKey` (a Mac's FileVault recovery key) and `profiles.listTemplates` (built-in profile templates).
- macOS: devices carry their platform; the catalog takes `platform` and lists each entry's `platforms` with their levels and OS floors.
- Breaking: catalog entries and keys lose `levels`, `min_os` and `deprecated_os` (now under `platforms`); tenants replace `min_os` with `min_ios` and `min_macos`.
- `getMe` returns `organizations` (empty for API clients and delegated tokens).

## 0.1.0

First release.

- Go and Python SDKs over every public operation of the mdm API: tenants, members, groups, devices, settings, profiles, assignments, commands, tenant queries, activity, tokens, account, webhooks, and credential holders.
- Account client credentials and delegated tokens.
- Retries on transient failures with a stable Idempotency-Key; typed errors by problem code; lists as iterators, which follow a paged list's cursor.
- Webhook verification (Standard Webhooks, secret rotation) and typed events.
- Docs site with an in-browser terminal, an agent skill, and llms.txt.
