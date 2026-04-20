package main

import (
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	_ "github.com/lib/pq"
)

var (
	db           *sql.DB
	userSessions = make(map[int64]string)
	muTg         sync.Mutex
)

// --- STRUCTURES ---
type AuthRequest struct {
	Phone string `json:"phone"`
}

type VerifyRequest struct {
	Phone   string `json:"phone"`
	SmsCode string `json:"sms_code"`
}

// --- DATABASE INIT ---
func initDB(connStr string) {
	var err error
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("❌ Database init error:", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err = db.Ping(); err != nil {
		log.Fatal("❌ Database unreachable:", err)
	}

	db.Exec(`CREATE TABLE IF NOT EXISTS verifications (
		session_id VARCHAR(100) PRIMARY KEY, 
		phone VARCHAR(30) NOT NULL, 
		code VARCHAR(6),
		status VARCHAR(20) DEFAULT 'PENDING', 
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`)
	log.Println("✅ Database connected successfully")
}

// --- UTILS ---
func generateSessionID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return fmt.Sprintf("SESS-%x", b)
}

func cleanPhoneNumber(phone string) string {
	p := strings.ReplaceAll(phone, " ", "")
	p = strings.ReplaceAll(p, "-", "")
	p = strings.ReplaceAll(p, "(", "")
	p = strings.ReplaceAll(p, ")", "")
	p = strings.ReplaceAll(p, "+", "")
	return p
}

// --- TELEGRAM BOT LOGIC ---
func startTelegramBot(botToken string) {
	bot, err := tgbotapi.NewBotAPI(botToken)
	if err != nil {
		log.Fatalf("Telegram Bot Error: %v", err)
	}
	log.Printf("🤖 Bot authorized on account %s", bot.Self.UserName)

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60
	updates := bot.GetUpdatesChan(u)

	for update := range updates {
		if update.Message == nil {
			continue
		}
		chatID := update.Message.Chat.ID

		// Handle /start <session_id>
		if update.Message.IsCommand() && update.Message.Command() == "start" {
			sessionID := update.Message.CommandArguments()
			if sessionID == "" {
				continue
			}
			muTg.Lock()
			userSessions[chatID] = sessionID
			muTg.Unlock()

			msg := tgbotapi.NewMessage(chatID, "Press the button below to verify your phone number:")
			btn := tgbotapi.NewKeyboardButtonContact("📱 Share Contact")
			msg.ReplyMarkup = tgbotapi.NewReplyKeyboard(tgbotapi.NewKeyboardButtonRow(btn))
			bot.Send(msg)
			continue
		}

		// Handle contact sharing
		if update.Message.Contact != nil {
			muTg.Lock()
			sessionID, exists := userSessions[chatID]
			muTg.Unlock()
			if !exists {
				continue
			}

			tgPhone := cleanPhoneNumber(update.Message.Contact.PhoneNumber)
			var sitePhone string
			err := db.QueryRow("SELECT phone FROM verifications WHERE session_id = $1", sessionID).Scan(&sitePhone)
			if err != nil {
				continue
			}

			if tgPhone != sitePhone {
				bot.Send(tgbotapi.NewMessage(chatID, "❌ The number differs from the one specified on the site!"))
				continue
			}

			// Generate 6-digit OTP
			code := fmt.Sprintf("%06d", func() int {
				c, _ := rand.Prime(rand.Reader, 20)
				return int(c.Int64() % 1000000)
			}())

			db.Exec("UPDATE verifications SET code = $1, status = 'VERIFIED' WHERE session_id = $2", code, sessionID)

			msg := tgbotapi.NewMessage(chatID, "✅ Number verified!\n\nYour OTP code: *"+code+"*")
			msg.ParseMode = "Markdown"
			msg.ReplyMarkup = tgbotapi.NewRemoveKeyboard(true)
			bot.Send(msg)

			muTg.Lock()
			delete(userSessions, chatID)
			muTg.Unlock()
		}
	}
}

// --- HTTP HANDLERS ---
func requestAuthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var req AuthRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	cleanPhone := cleanPhoneNumber(req.Phone)
	sessionID := generateSessionID()

	db.Exec("INSERT INTO verifications (session_id, phone, status) VALUES ($1, $2, 'PENDING')", sessionID, cleanPhone)

	botUsername := os.Getenv("TELEGRAM_BOT_USERNAME")
	botURL := fmt.Sprintf("https://t.me/%s?start=%s", botUsername, sessionID)

	json.NewEncoder(w).Encode(map[string]string{
		"session_id": sessionID,
		"bot_url":    botURL,
	})
}

func verifyAuthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var req VerifyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	cleanPhone := cleanPhoneNumber(req.Phone)
	var realCode, status string
	err := db.QueryRow("SELECT code, status FROM verifications WHERE phone = $1 ORDER BY created_at DESC LIMIT 1", cleanPhone).Scan(&realCode, &status)

	if err != nil || status != "VERIFIED" || realCode != req.SmsCode {
		w.WriteHeader(http.StatusForbidden)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid verification code"})
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "Successfully authenticated"})
}

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	botToken := os.Getenv("TELEGRAM_BOT_TOKEN")

	if dbURL == "" || botToken == "" {
		log.Fatal("Environment variables DATABASE_URL and TELEGRAM_BOT_TOKEN are required")
	}

	initDB(dbURL)
	go startTelegramBot(botToken)

	mux := http.NewServeMux()
	mux.HandleFunc("/api/auth/request", requestAuthHandler)
	mux.HandleFunc("/api/auth/verify", verifyAuthHandler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server := &http.Server{Addr: ":" + port, Handler: mux}
	log.Printf("🚀 Auth microservice running on port %s", port)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Server error: %v", err)
	}
}
