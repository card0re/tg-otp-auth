# Telegram OTP Authenticator 🔐

A lightweight, secure microservice written in **Go** that uses Telegram as a passwordless authentication provider (2FA/OTP). This service completely eliminates the need for expensive SMS gateways (like Twilio) by validating users through a Telegram bot.

## 🚀 Features
- **Passwordless Auth:** Users authenticate via their Telegram account.
- **Cost-Effective:** Zero cost per message, bypassing standard SMS carrier fees.
- **Concurrency-Ready:** Telegram bot runs in a separate goroutine, handling multiple users via `sync.Mutex` session mapping.
- **Persistent State:** Tracks session verification statuses securely using PostgreSQL.
- **Isolated & Scalable:** Designed as a standalone microservice that can be easily integrated into any existing backend architecture.

## 🛠 Tech Stack
- **Language:** Go 1.20+ (Standard `net/http` routing)
- **Database:** PostgreSQL (Storage via `database/sql` & `lib/pq`)
- **Integration:** Telegram Bot API (via `go-telegram-bot-api/v5`)

## ⚙️ Run

Prerequisites: Go, PostgreSQL, a bot token from [@BotFather](https://t.me/BotFather).

```bash
git clone https://github.com/card0re/tg-otp-auth.git
cd tg-otp-auth
export DATABASE_URL="postgres://user:pass@localhost:5432/auth?sslmode=disable"
export TELEGRAM_BOT_TOKEN=<bot token>
export TELEGRAM_BOT_USERNAME=<bot username without @>
go run .    # listens on :8080 (override with PORT); table is created automatically
```

## 🔄 Flow

1. `POST /api/auth/request` `{"phone":"+15551234567"}` → returns `session_id` and a `bot_url` deep link.
2. User opens the link and shares their contact; the bot checks the number matches and replies with a 6-digit code.
3. `POST /api/auth/verify` `{"phone":"+15551234567","sms_code":"123456"}` → confirms the session.
