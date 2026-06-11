package sqlite

import (
	"database/sql"
	"fmt"
	"time"

	"denethome/internal/domain"

	_ "github.com/mattn/go-sqlite3"
)

var _ domain.DeviceRepository = (*DevicesRepository)(nil)

type DevicesRepository struct {
	db *sql.DB
}

func NewDevicesRepository(db *sql.DB) *DevicesRepository {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS devices (
		mac          				TEXT PRIMARY KEY,
		ip           				TEXT,
		vendor       				TEXT,
		first_seen   				DATETIME,
		last_seen    				DATETIME,
		is_universally_administered BOOLEAN,
		name		 				TEXT,
		type						TEXT,
		is_known					BOOLEAN DEFAULT FALSE
	)`)
	if err != nil {
		panic(fmt.Sprintf("error creando tabla devices: %v", err))
	}

	return &DevicesRepository{db: db}
}

func (r *DevicesRepository) FindAll() ([]domain.Device, error) {
	rows, err := r.db.Query(`
		SELECT mac, ip, vendor, first_seen, last_seen, is_universally_administered, name, type, is_known
		FROM devices
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var devices []domain.Device

	for rows.Next() {
		var d domain.Device
		err := rows.Scan(
			&d.MAC,
			&d.IP,
			&d.Vendor,
			&d.FirstSeen,
			&d.LastSeen,
			&d.IsUniversallyAdministeredMac,
			&d.Name,
			&d.Type,
			&d.IsKnown,
		)
		if err != nil {
			return nil, err
		}
		devices = append(devices, d)
	}

	return devices, nil
}

func (r *DevicesRepository) FindByMAC(mac string) (*domain.Device, error) {
	row := r.db.QueryRow(
		"SELECT mac, ip, vendor, first_seen, last_seen, is_universally_administered, name, type, is_known FROM devices WHERE mac = ?",
		mac,
	)

	var d domain.Device
	err := row.Scan(&d.MAC, &d.IP, &d.Vendor, &d.FirstSeen, &d.LastSeen, &d.IsUniversallyAdministeredMac, &d.Name, &d.Type, &d.IsKnown)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // ← no encontrado, pero no es un error real
		}
		return nil, err // ← error genuino de BD
	}
	return &d, nil
}

func (r *DevicesRepository) SaveOrUpdate(d domain.Device) error {
	_, err := r.db.Exec(`
        INSERT INTO devices(mac, ip, vendor, first_seen, last_seen, is_universally_administered, name, type, is_known)
        VALUES(?, ?, ?, ?, ?, ?, '', '', FALSE)
        ON CONFLICT(mac) DO UPDATE SET
            ip            = excluded.ip,
            vendor        = excluded.vendor,
            last_seen     = excluded.last_seen,
            is_universally_administered = excluded.is_universally_administered
    `, d.MAC, d.IP, d.Vendor, d.FirstSeen, d.LastSeen, d.IsUniversallyAdministeredMac)
	return err
}

func (r *DevicesRepository) UpdateNameAndType(mac string, name string, deviceType string) error {
	_, err := r.db.Exec(`
		UPDATE devices SET name = ?, type = ? WHERE mac = ?
	`, name, deviceType, mac)
	return err
}

func (r *DevicesRepository) SetKnown(mac string, isKnown bool) error {
	_, err := r.db.Exec(`
		UPDATE devices SET is_known = ? WHERE mac = ?
	`, isKnown, mac)
	return err
}

func (r *DevicesRepository) DeleteDevice(mac string) error {
	_, err := r.db.Exec(`DELETE FROM devices WHERE mac = ?`, mac)
	return err
}

func (r *DevicesRepository) GetSummary() (*domain.DeviceSummary, error) {
	summary := &domain.DeviceSummary{}

	// Total, activos e inactivos
	err := r.db.QueryRow(`
		SELECT
			COUNT(*) AS total,
			SUM(CASE WHEN last_seen >= datetime('now', '-30 seconds') THEN 1 ELSE 0 END) AS active,
			SUM(CASE WHEN last_seen < datetime('now', '-30 seconds') THEN 1 ELSE 0 END) AS inactive
		FROM devices
	`).Scan(&summary.Total, &summary.Active, &summary.Inactive)
	if err != nil {
		return nil, fmt.Errorf("error obteniendo totales: %w", err)
	}

	// Tipo más común (si hay empate devuelve uno, si no hay tipos devuelve vacío)
	var mostCommonType sql.NullString
	var mostCommonTypeCount int
	err = r.db.QueryRow(`
		SELECT type, COUNT(*) as count FROM devices
		WHERE type != '' AND type IS NOT NULL AND type != 'UNKWON'
		GROUP BY type
		ORDER BY COUNT(*) DESC, RANDOM()
		LIMIT 1
	`).Scan(&mostCommonType, &mostCommonTypeCount)
	if err != nil && err != sql.ErrNoRows {
		return nil, fmt.Errorf("error obteniendo tipo más común: %w", err)
	}
	if mostCommonType.Valid {
		summary.MostCommonType = mostCommonType.String
		summary.MostCommonTypeCount = mostCommonTypeCount
	}

	// MACs administradas localmente
	err = r.db.QueryRow(`
		SELECT COUNT(*) FROM devices WHERE is_universally_administered = FALSE
	`).Scan(&summary.LocalMACCount)
	if err != nil {
		return nil, fmt.Errorf("error obteniendo MACs locales: %w", err)
	}

	// Dispositivos no registrados (sin nombre y sin tipo)
	// err = r.db.QueryRow(`
	// 	SELECT COUNT(*) FROM devices
	// 	WHERE (name = '' OR name IS NULL) AND (type = '' OR type IS NULL or type = 'UNKWON')
	// `).Scan(&summary.UnregisteredCount)
	err = r.db.QueryRow(`
		SELECT COUNT(*) FROM devices
		WHERE (is_known = 0 OR is_known IS NULL)
	`).Scan(&summary.UnregisteredCount)
	if err != nil {
		return nil, fmt.Errorf("error obteniendo no registrados: %w", err)
	}

	// Vendor más repetido — si hay empate o todos distintos, uno random
	var topVendor sql.NullString
	var topVendorCount int
	err = r.db.QueryRow(`
		SELECT vendor, COUNT(*) as count FROM devices
		WHERE vendor != '' AND vendor IS NOT NULL
		GROUP BY vendor
		ORDER BY COUNT(*) DESC, RANDOM()
		LIMIT 1
	`).Scan(&topVendor, &topVendorCount)
	if err != nil && err != sql.ErrNoRows {
		return nil, fmt.Errorf("error obteniendo vendor top: %w", err)
	}
	if topVendor.Valid {
		summary.TopVendor = topVendor.String
		summary.TopVendorCount = topVendorCount
	}

	return summary, nil
}

// Devuelve un mapa ip → nombre para dispositivos vistos en los últimos N minutos
func (r *DevicesRepository) FindRecentNamesByIP(since time.Time) (map[string]string, error) {
	rows, err := r.db.Query(`
        SELECT ip, name
        FROM devices
        WHERE name IS NOT NULL 
          AND name != ''
          AND datetime(last_seen) >= datetime(?)
    `, since.UTC().Format("2006-01-02 15:04:05"))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[string]string)
	for rows.Next() {
		var ip, name string
		if err := rows.Scan(&ip, &name); err != nil {
			return nil, err
		}
		result[ip] = name
	}
	return result, rows.Err()
}
