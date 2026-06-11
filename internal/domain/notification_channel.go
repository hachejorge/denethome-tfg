package domain

type NotificationChannel struct {
	Type    string // email o telegram
	Enabled bool
	Key     string // email, chat_id
	Value   string // tu@gmail.com o 123456
}
