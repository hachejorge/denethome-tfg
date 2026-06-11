package sqlite

import (
	"database/sql"
	"fmt"

	"denethome/internal/domain"

	_ "github.com/mattn/go-sqlite3"
)

var _ domain.AlertPreferencesRepository = (*AlertPreferencesRepository)(nil)

type AlertPreferencesRepository struct {
	db *sql.DB
}

func NewAlertPreferencesRepository(db *sql.DB) *AlertPreferencesRepository {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS alert_preferences (
		alert_type TEXT PRIMARY KEY,
		enabled    BOOLEAN NOT NULL DEFAULT 1
	)`)
	if err != nil {
		panic(fmt.Sprintf("error creando tabla alert_preferences: %v", err))
	}

	// Estado inicial: todos los tipos de alerta conocidos activados por defecto
	defaultAlerts := []string{
		"new_device",
		"ip_threat",
		"too_much_traffic",
	}

	for _, alertType := range defaultAlerts {
		_, err := db.Exec(`
			INSERT OR IGNORE INTO alert_preferences(alert_type, enabled)
			VALUES(?, 1)
		`, alertType)
		if err != nil {
			panic(fmt.Sprintf("error insertando preferencia por defecto %s: %v", alertType, err))
		}
	}

	return &AlertPreferencesRepository{db: db}
}

func (r *AlertPreferencesRepository) IsEnabled(alertType string) (bool, error) {
	var enabled bool
	err := r.db.QueryRow(`
		SELECT enabled FROM alert_preferences WHERE alert_type = ?
	`, alertType).Scan(&enabled)

	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return enabled, nil
}

// SetEnabled reemplaza el conjunto de tipos habilitados.
// Los tipos que no aparezcan en la lista quedan deshabilitados.
func (r *AlertPreferencesRepository) SetEnabled(alertTypes []string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Deshabilitar todos primero
	if _, err := tx.Exec(`UPDATE alert_preferences SET enabled = 0`); err != nil {
		return err
	}

	// Habilitar los indicados, insertando si no existían
	stmt, err := tx.Prepare(`
		INSERT INTO alert_preferences(alert_type, enabled)
		VALUES(?, 1)
		ON CONFLICT(alert_type) DO UPDATE SET enabled = 1
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, alertType := range alertTypes {
		if _, err := stmt.Exec(alertType); err != nil {
			return fmt.Errorf("error habilitando alerta %s: %w", alertType, err)
		}
	}

	return tx.Commit()
}

func (r *AlertPreferencesRepository) FindAll() ([]domain.AlertPreference, error) {
	rows, err := r.db.Query(`SELECT alert_type, enabled FROM alert_preferences`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var prefs []domain.AlertPreference
	for rows.Next() {
		var ap domain.AlertPreference
		if err := rows.Scan(&ap.AlertType, &ap.Enabled); err != nil {
			return nil, err
		}
		prefs = append(prefs, ap)
	}
	return prefs, rows.Err()
}
