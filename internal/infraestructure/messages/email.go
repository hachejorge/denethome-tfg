package messages

import (
	"denethome/internal/domain"
	"fmt"
	"net/smtp"
	"os"
)

type GmailNotifier struct{}

func (g *GmailNotifier) Notify(alert domain.Alert, config map[string]string) error {
	from := os.Getenv("NOTIFY_GMAIL_FROM")         // tu correo Gmail
	password := os.Getenv("NOTIFY_GMAIL_APP_PASS") // contraseña de aplicación
	to := config["email"]                          // ← viene de BD

	auth := smtp.PlainAuth("", from, password, "smtp.gmail.com")

	subject := fmt.Sprintf("ALERT [%s]", alert.Type)
	body := fmt.Sprintf(
		"From: %s\r\nTo: %s\r\nSubject: %s\r\n\r\n%s\r\n",
		from, to, subject, alert.Message,
	)

	return smtp.SendMail("smtp.gmail.com:587", auth, from, []string{to}, []byte(body))
}
