package messages

import (
	"denethome/internal/domain"
	"fmt"
	"net/http"
	"net/url"
	"os"
)

type TelegramNotifier struct{}

func (t *TelegramNotifier) Notify(alert domain.Alert, config map[string]string) error {
	botToken := os.Getenv("NOTIFY_TELEGRAM_BOT_TOKEN")
	chatID := config["chat_id"]

	apiURL := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", botToken)

	data := url.Values{}
	data.Set("chat_id", chatID)
	data.Set("text", alert.Type+": "+alert.Message)

	_, err := http.PostForm(apiURL, data)
	return err
}
