# TRON Resource Scanner

Scans a TRON address for incoming resource delegations (bandwidth or energy) using the [TronGrid](https://www.trongrid.io/) API and reports results via a Telegram bot.

## Architecture

```
cmd/server/main.go       — application entrypoint
config/config.go         — environment-based configuration
internal/domain/         — domain models
internal/service/        — scan business logic
internal/trongrid/       — TronGrid HTTP client
internal/tgbot/          — Telegram bot handlers
```

## Configuration

| Variable | Required | Description |
|----------|----------|-------------|
| `TELEGRAM_BOT_TOKEN` | yes | Telegram bot token from [@BotFather](https://t.me/BotFather) |
| `TELEGRAM_ADMINS` | yes | Comma-separated Telegram user IDs allowed to run commands |
| `TRONGRID_API_KEY` | no | TronGrid API key (recommended for higher rate limits) |
| `TRONGRID_URL` | no | TronGrid base URL (default: `https://api.trongrid.io`) |

## Usage

```bash
export TELEGRAM_BOT_TOKEN="your-bot-token"
export TELEGRAM_ADMINS="123456789"
export TRONGRID_API_KEY="your-api-key"   # optional

go run ./cmd/server
```

### Telegram commands

```
/scan <address> <duration>   Scan delegations to an address
/help                        Show usage
```

**Duration examples:** `1m`, `5m`, `30m`, `1h`, `1d` (maximum 1 day)

**Example:**
```
/scan TLa2f6VPqDgRE67v1736s7bJ8Ray5wYjU7 1h
```

The bot returns each delegator address, resource type (`BANDWIDTH` or `ENERGY`), and how many times they delegated during the period.

## Build

```bash
go build -o bin/server ./cmd/server
```
