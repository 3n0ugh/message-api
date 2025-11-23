package main

import (
	"encoding/json"
	"fmt"
	"github.com/3n0ugh/message-api/internal/tools/logger"
	"net/http"
	"os"
	"time"

	"log/slog"

	"github.com/google/uuid"
)

type WebhookRequest struct {
	To      string `json:"to"`
	Content string `json:"content"`
}

type WebhookResponse struct {
	Message   string `json:"message"`
	MessageID string `json:"messageId"`
}

func main() {
	logger.InitLogger(slog.LevelInfo)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	http.HandleFunc("/send", handleWebhook)
	http.HandleFunc("/health", handleHealth)

	logger.Info("Webhook service starting", "port", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		logger.Error("webhook service listen failed", "error", err.Error())
		os.Exit(1)
	}
}

func handleWebhook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req WebhookRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.To == "" || req.Content == "" {
		http.Error(w, "to and content are required", http.StatusBadRequest)
		return
	}

	messageID := generateMessageID()
	logger.Info("Webhook received", "to", req.To, "content_length", len(req.Content), "message_id", messageID)

	response := WebhookResponse{
		Message:   "Message sent successfully",
		MessageID: messageID,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func generateMessageID() string {
	return fmt.Sprintf("msg_%s_%d", uuid.New().String()[:8], time.Now().UnixNano()%1000000)
}
