// internal/infraestructure/persistence/sqlite/traffic_minute_repository.go
package sqlite

import (
	"database/sql"
	"fmt"
	"time"

	"denethome/internal/domain"

	_ "github.com/mattn/go-sqlite3"
)

var _ domain.TrafficMinuteRepository = (*TrafficMinuteRepository)(nil)

type TrafficMinuteRepository struct {
	db *sql.DB
}

func NewTrafficMinuteRepository(db *sql.DB) *TrafficMinuteRepository {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS traffic_minute (
			bucket_time DATETIME NOT NULL,
			ip          TEXT     NOT NULL,
			direction   TEXT     NOT NULL,
			bytes       INTEGER  NOT NULL DEFAULT 0,
			PRIMARY KEY (bucket_time, ip, direction)
		)
	`)
	if err != nil {
		panic(fmt.Sprintf("error creando tabla traffic_minute: %v", err))
	}

	return &TrafficMinuteRepository{db: db}
}

// Upsert inserta un registro o acumula los bytes si la clave ya existe.
func (r *TrafficMinuteRepository) Upsert(record domain.TrafficMinute) error {
	_, err := r.db.Exec(`
		INSERT INTO traffic_minute (bucket_time, ip, direction, bytes)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(bucket_time, ip, direction)
		DO UPDATE SET bytes = bytes + excluded.bytes
	`,
		record.TimeBucket.UTC().Format(time.RFC3339),
		record.IP,
		record.Direction,
		record.Bytes,
	)
	return err
}

// FindByIP devuelve los registros de una IP desde `since`.
func (r *TrafficMinuteRepository) FindByIP(ip string, since time.Time) ([]domain.TrafficMinute, error) {
	rows, err := r.db.Query(`
		SELECT bucket_time, ip, direction, bytes
		FROM traffic_minute
		WHERE ip = ? AND bucket_time >= ?
		ORDER BY bucket_time ASC
	`, ip, since.UTC().Format(time.RFC3339))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanTrafficRows(rows)
}

// FindAll devuelve todos los registros desde `since`.
func (r *TrafficMinuteRepository) FindAll(since time.Time) ([]domain.TrafficMinute, error) {
	rows, err := r.db.Query(`
		SELECT bucket_time, ip, direction, bytes
		FROM traffic_minute
		WHERE bucket_time >= ?
		ORDER BY bucket_time ASC
	`, since.UTC().Format(time.RFC3339))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanTrafficRows(rows)
}

// DeleteOlderThan elimina registros anteriores al umbral dado.
func (r *TrafficMinuteRepository) DeleteOlderThan(threshold time.Time) error {
	_, err := r.db.Exec(`
		DELETE FROM traffic_minute
		WHERE bucket_time < ?
	`, threshold.UTC().Format(time.RFC3339))
	return err
}

// PruneOlderThanHour elimina registros con más de 1 hora de antigüedad.
func (r *TrafficMinuteRepository) PruneOlderThanHour() error {
	_, err := r.db.Exec(`
		DELETE FROM traffic_minute
		WHERE bucket_time < datetime('now', '-1 hour')
	`)
	return err
}

// ── helpers ───────────────────────────────────────────────────────────────────

func scanTrafficRows(rows *sql.Rows) ([]domain.TrafficMinute, error) {
	var records []domain.TrafficMinute

	for rows.Next() {
		var (
			bucketStr string
			rec       domain.TrafficMinute
		)
		if err := rows.Scan(&bucketStr, &rec.IP, &rec.Direction, &rec.Bytes); err != nil {
			return nil, err
		}

		t, err := time.Parse(time.RFC3339, bucketStr)
		if err != nil {
			// Fallback a formato datetime de SQLite
			t, err = time.Parse("2006-01-02 15:04:05", bucketStr)
			if err != nil {
				return nil, fmt.Errorf("error parseando bucket_time %q: %w", bucketStr, err)
			}
		}
		rec.TimeBucket = t
		records = append(records, rec)
	}

	return records, rows.Err()
}
