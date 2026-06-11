package sqlite

import (
	"database/sql"
	"fmt"

	"denethome/internal/domain"

	_ "github.com/mattn/go-sqlite3"
)

var _ domain.NotificationChannelRepository = (*NotificationChannelRepository)(nil)

type NotificationChannelRepository struct {
	db *sql.DB
}

func NewNotificationChannelRepository(db *sql.DB) *NotificationChannelRepository {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS notification_channels (
		id      INTEGER PRIMARY KEY AUTOINCREMENT,
		type    TEXT NOT NULL,
		enabled BOOLEAN NOT NULL DEFAULT 0,
		key     TEXT NOT NULL,
		value   TEXT NOT NULL
	)`)
	if err != nil {
		panic(fmt.Sprintf("error creando tabla notification_channels: %v", err))
	}

	// Estado inicial: inserta canales por defecto solo si la tabla está vacía
	var count int
	err = db.QueryRow(`SELECT COUNT(*) FROM notification_channels`).Scan(&count)
	if err != nil {
		panic(fmt.Sprintf("error comprobando notification_channels: %v", err))
	}

	if count == 0 {
		// Cambia los defaults:
		defaults := []domain.NotificationChannel{
			{Type: "email", Enabled: true, Key: "email", Value: "jorgeh2004hsj@gmail.com"},
			{Type: "telegram", Enabled: true, Key: "chat_id", Value: "7859725843"},
		}
		for _, ch := range defaults {
			_, err := db.Exec(
				`INSERT INTO notification_channels(type, enabled, key, value) VALUES(?, ?, ?, ?)`,
				ch.Type, ch.Enabled, ch.Key, ch.Value,
			)
			if err != nil {
				panic(fmt.Sprintf("error insertando canal por defecto %s: %v", ch.Type, err))
			}
		}
	}

	return &NotificationChannelRepository{db: db}
}

func (r *NotificationChannelRepository) GetEnabledChannels() ([]domain.NotificationChannel, error) {
	rows, err := r.db.Query(`
		SELECT type, enabled, key, value
		FROM notification_channels
		WHERE enabled = 1
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var channels []domain.NotificationChannel
	for rows.Next() {
		var ch domain.NotificationChannel
		err := rows.Scan(&ch.Type, &ch.Enabled, &ch.Key, &ch.Value)
		if err != nil {
			return nil, err
		}
		channels = append(channels, ch)
	}
	return channels, nil
}

// SetChannels reemplaza por completo la configuración de canales.
// Útil para actualizaciones desde la API (e.g. cambiar email, activar telegram, etc.).
func (r *NotificationChannelRepository) SetChannels(channels []domain.NotificationChannel) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.Exec(`DELETE FROM notification_channels`)
	if err != nil {
		return err
	}

	stmt, err := tx.Prepare(`
		INSERT INTO notification_channels(type, enabled, key, value)
		VALUES(?, ?, ?, ?)
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, ch := range channels {
		if _, err := stmt.Exec(ch.Type, ch.Enabled, ch.Key, ch.Value); err != nil {
			return fmt.Errorf("error insertando canal %s: %w", ch.Type, err)
		}
	}

	return tx.Commit()
}

func (r *NotificationChannelRepository) GetAllChannels() ([]domain.NotificationChannel, error) {
	rows, err := r.db.Query(`
		SELECT type, enabled, key, value
		FROM notification_channels
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var channels []domain.NotificationChannel
	for rows.Next() {
		var ch domain.NotificationChannel
		err := rows.Scan(&ch.Type, &ch.Enabled, &ch.Key, &ch.Value)
		if err != nil {
			return nil, err
		}
		channels = append(channels, ch)
	}
	return channels, nil
}
