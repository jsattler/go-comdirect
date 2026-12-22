`comdirect` CLI
===
`comdirect` CLI tool lets you interact with your comdirect account, depot, documents and other resources.

Install
---
```shell
go install github.com/jsattler/go-comdirect/comdirect@main
```

Getting Started
---
```shell
comdirect auth login
comdirect report list
comdirect account-transaction list --account 4711 --since 2026-12-01
```

Every command has the form `comdirect NOUN VERB [FLAGS]`. Run `comdirect help` for all commands, or add `--help` to a
command for its details.

| Command | Description |
|---|---|
| `auth login`, `auth logout`, `auth status` | Manage the session |
| `account list`, `account get` | Accounts with their balances |
| `account-transaction list` | Transactions of an account (short: `atx`) |
| `depot list` | Depots |
| `depot-position list`, `depot-position get` | Positions of a depot (short: `pos`) |
| `document list`, `document download` | Postbox documents (short: `doc`) |
| `report list` | Balances of all products with their total |

### Authentication
```shell
comdirect auth login
```
You're asked for your credentials and have to approve the login in the photoTAN app. To skip the prompts, set
`COMDIRECT_USERNAME`, `COMDIRECT_PASSWORD`, `COMDIRECT_CLIENT_ID` and `COMDIRECT_CLIENT_SECRET`.

After a successful login, the credentials are stored in one of the following locations depending on your OS:
* OS X KeyChain
* Secret Service dbus interface (GNOME Keyring)
* Windows Credentials Manager

An expired session is refreshed automatically. If that's no longer possible, the next command asks for a new photoTAN
approval. Use `--no-input` to fail instead, e.g. in scripts.

`comdirect auth status` shows whether the stored session is still active. `comdirect auth logout` revokes the session and
removes everything that was stored.

### Choosing an account or depot
`--account` (`-a`) and `--depot` (`-d`) accept the ID, the display ID, the IBAN of an account, or a unique ending of them
with at least 4 characters. Without the flag, `COMDIRECT_ACCOUNT` or `COMDIRECT_DEPOT` is used. If you only have one
account or depot, you don't need to choose.

```shell
comdirect account get --account DE00123456780000004711
comdirect account-transaction list -a 4711
comdirect depot-position list
```

### Transactions
```shell
comdirect account-transaction list -a 4711 --limit 50
comdirect account-transaction list -a 4711 --all
comdirect account-transaction list -a 4711 --since 2026-11-01 --until 2026-11-30
```
With `--since` or `--until`, all booked transactions in the period are listed.

### Documents
```shell
comdirect document list --all
comdirect document download --document <id> --document <id>
comdirect document download --all --dir ~/bank
```
Existing files are overwritten.

### Output
| Format | Description |
|---|---|
| `-o table` | Plain columns (default) |
| `-o wide` | Plain columns with more details |
| `-o json` | The response of the API |
| `-o csv` | Comma-separated values |
| `-o markdown` | Markdown table |

`--columns` selects the columns. An unknown name lists the available ones.

```shell
comdirect account-transaction list -a 4711 --all -o csv --columns date,remitter,amount,info > transactions.csv
```

Only data is written to stdout. Prompts, hints and errors are written to stderr.

### Exit codes
| Code | Meaning |
|---|---|
| 0 | Success |
| 1 | The request or something else failed |
| 2 | Invalid usage |
| 3 | The account, depot or document was not found or is ambiguous |
| 4 | Login required |
| 130 | Interrupted |

### Deprecated commands
These keep working for one release and then go away. Most of them print a warning:

| Old | New |
|---|---|
| `login`, `logout` | `auth login`, `auth logout` |
| `account`, `account balance` | `account list` |
| `account transaction <id>` | `account-transaction list --account <id>` |
| `depot` | `depot list` |
| `depot position <id>` | `depot-position list --depot <id>` |
| `document` | `document list` |
| `document --download --folder <dir> <id>` | `document download --dir <dir> --document <id>` |
| `report` | `report list` |
| `--format` | `--output` |
| `--index`, `--count` | `--limit`, `--all` |
