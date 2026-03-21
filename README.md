# splitwise

A simple CLI to query your Splitwise data as JSON. Authenticate once, then pipe your expenses, friends, groups, and more into `jq`, scripts, or AI tools.

## Install

### Go (any platform)

```
go install github.com/kateleext/splitwise@latest
```

Requires [Go 1.21+](https://go.dev/dl/). The binary lands in `$GOPATH/bin` (usually `~/go/bin`) — make sure that's in your `PATH`.

### Homebrew (macOS / Linux)

```
brew install kateleext/tap/splitwise
```

### Windows (manual)

1. Download `splitwise_windows_amd64.exe` from [Releases](https://github.com/kateleext/splitwise/releases)
2. Rename to `splitwise.exe`
3. Move to a folder in your `PATH` (e.g. `C:\Users\YourName\bin`)

### Build from source

```
git clone https://github.com/kateleext/splitwise.git
cd splitwise
make install
```

## Setup

Run any command and you'll be prompted to log in:

```
splitwise me
```

This opens your browser to Splitwise's OAuth page. Sign in and approve access — the CLI catches the callback automatically and saves your token to `~/.config/splitwise-cli/token.json`.

That's it. You're authenticated for all future commands.

## Commands

| Command | Description |
|---------|-------------|
| `splitwise expenses` | List your expenses |
| `splitwise friends` | List your friends with balances |
| `splitwise groups` | List your groups |
| `splitwise currencies` | List supported currencies |
| `splitwise categories` | List expense categories |
| `splitwise me` | Show your profile |
| `splitwise login` | Force re-authentication |
| `splitwise logout` | Remove saved token |

### Expense filters

```
splitwise expenses --limit 50
splitwise expenses --dated-after 2024-01-01
splitwise expenses --dated-before 2024-12-31
splitwise expenses --group-id 12345
splitwise expenses --friend-id 678
splitwise expenses --offset 20
splitwise expenses --updated-after 2024-06-01
```

## Examples

```bash
# Get your 10 most recent expenses
splitwise expenses --limit 10

# All expenses from 2024 as JSON
splitwise expenses --limit 100 --dated-after 2024-01-01 --dated-before 2024-12-31

# List what friends owe you
splitwise friends | jq '.friends[] | {name: (.first_name + " " + .last_name), balance: .balance}'

# Expense descriptions only
splitwise expenses | jq '.expenses[].description'
```

All output is JSON, designed to be piped into `jq` or consumed by other tools.

## Uninstall

```bash
# Remove the binary
rm $(which splitwise)

# Remove saved credentials
rm -rf ~/.config/splitwise-cli
```

## License

MIT
