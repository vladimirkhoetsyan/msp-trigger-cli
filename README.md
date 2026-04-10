# mspt — MSP Trigger CLI

The official command-line interface for the [MSP Trigger](https://msptrigger.com) lead generation platform.

Manage your lead pipeline, generate AI outreach messages, track social posts, and submit scanner batches — all from your terminal.

**Documentation:**
- [Full command reference](docs/COMMANDS.md) — every command, flag, and example
- [Cheatsheet](docs/CHEATSHEET.md) — one-page quick reference

## Installation

### From source

```bash
git clone https://github.com/vladimirkhoetsyan/mspt-cli.git
cd mspt-cli
go build -o mspt .
sudo mv mspt /usr/local/bin/
```

### Homebrew (coming soon)

```bash
brew install vladimirkhoetsyan/tap/mspt
```

## Getting Started

```bash
# Authenticate with your MSP Trigger account
mspt auth login

# View your pipeline overview
mspt dashboard

# List leads in your "to contact" stage
mspt pipeline list --stage to_contact --sort score

# Show details on a specific lead
mspt pipeline show 42

# Generate AI outreach messages
mspt pipeline message 42

# Move a lead through the pipeline
mspt pipeline move 42 contacted
mspt pipeline move 42 deal_closed --metadata '{"deal_value": 15000}'

# Log an interaction
mspt interactions add 42 --type email --content "Sent initial outreach"
```

## Commands

| Command | Description |
|---------|-------------|
| `mspt auth login` | Authenticate with email/password (or `--token`) |
| `mspt auth logout` | Revoke token and clear local credentials |
| `mspt auth status` | Show current authentication state |
| `mspt me` | Show your profile and MSP details |
| `mspt dashboard` | Show pipeline stage counts |
| `mspt pipeline list` | List leads with filtering and sorting |
| `mspt pipeline show <id>` | Detailed view of a lead |
| `mspt pipeline move <id> <stage>` | Transition to a new stage |
| `mspt pipeline message <id>` | Generate AI outreach messages |
| `mspt interactions list <pipeline-id>` | List activity on a lead |
| `mspt interactions add <pipeline-id>` | Log a note, email, call, or meeting |
| `mspt social list` | List weekly social post assignments |
| `mspt social share <id>` | Record a published social URL |
| `mspt scan submit <file>` | Submit a scan batch (scanner API key required) |
| `mspt scan status <batch-id>` | Check batch processing status |
| `mspt scan configure-key` | Store your scanner API key |
| `mspt config show` | Print current configuration |
| `mspt config set <key> <value>` | Set a preference |
| `mspt completion <shell>` | Generate shell completions |
| `mspt version` | Print version info |

Every command supports `--help` for detailed usage.

## Output Formats

```bash
# Default: pretty table
mspt pipeline list

# JSON for scripting
mspt pipeline list --format json | jq '.data[].lead.domain_name'

# CSV for spreadsheets
mspt pipeline list --format csv > leads.csv
```

## Configuration

The CLI stores configuration at:
- macOS: `~/Library/Application Support/mspt/config.json`
- Linux: `~/.config/mspt/config.json`
- Windows: `%APPDATA%\mspt\config.json`

Config file is created with `0600` permissions (owner-only) since it contains auth tokens.

### Environment Variables

| Variable | Purpose |
|----------|---------|
| `MSPT_TOKEN` | Override stored Sanctum token (for CI/scripting) |
| `MSPT_SCANNER_API_KEY` | Override stored scanner API key |
| `MSPT_API_URL` | Override API base URL |
| `MSPT_FORMAT` | Override default output format |
| `MSPT_CONFIG_DIR` | Override config directory location |

## Authentication

The CLI uses two separate authentication domains:

1. **Sanctum tokens** — for MSP commands (`auth`, `me`, `dashboard`, `pipeline`, `interactions`, `social`). Obtained via email/password login.
2. **Scanner API keys** — for scan commands (`scan submit`, `scan status`). Pre-generated via the admin panel and pasted via `mspt scan configure-key`.

Every request the CLI sends includes the header `X-Client: cli`. The backend uses this to scope token operations to CLI sessions only, so logging in via the CLI does not invalidate an active web session and vice versa.

## Exit Codes

| Code | Meaning |
|------|---------|
| `0` | Success |
| `1` | General error |
| `2` | Authentication error (missing or invalid token) |
| `3` | Validation error (422) |
| `4` | Not found (404) |
| `5` | Network error |

## Development

```bash
# Build
go build -o mspt .

# Run tests
go test ./...

# Cross-compile
GOOS=linux GOARCH=amd64 go build -o dist/mspt-linux-amd64 .
GOOS=darwin GOARCH=arm64 go build -o dist/mspt-darwin-arm64 .
```

## License

MIT
