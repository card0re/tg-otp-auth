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

## ⚙️ Setup & Installation

### Prerequisites
- Go 1.20 or higher installed
- PostgreSQL database running
- A Telegram Bot Token (get it from [@BotFather](https://t.me/BotFather) on Telegram)

### 1. Clone the repository
```bash
git clone [https://github.com/card0re/tg-otp-auth.git](https://github.com/card0re/tg-otp-auth.git)
cd tg-otp-auth