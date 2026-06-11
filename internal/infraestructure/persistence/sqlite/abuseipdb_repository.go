package sqlite

import (
	"database/sql"
	"fmt"

	"denethome/internal/domain"
)

var _ domain.ThreatIntelRepository = (*AbuseIPDBRepository)(nil)

// AbuseIPDBRepository implementa domain.ThreatIntelRepository para la tabla
// específica de AbuseIPDB.
type AbuseIPDBRepository struct {
	db *sql.DB
}

// NewAbuseIPDBRepository construye el repositorio con la conexión DB proporcionada.
func NewAbuseIPDBRepository(db *sql.DB) *AbuseIPDBRepository {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS threat_intel_abuseipdb (
        ip            TEXT PRIMARY KEY,
        country       TEXT,
        is_tor        BOOLEAN DEFAULT FALSE,
        domain        TEXT,
        first_seen    DATETIME,
        last_checked  DATETIME,
        abuse_score   INTEGER DEFAULT 0,
        total_reports INTEGER DEFAULT 0
    )`)
	if err != nil {
		panic(fmt.Sprintf("error creando tabla threat_intel_abuseipdb: %v", err))
	}
	return &AbuseIPDBRepository{db: db}
}

// FindByIP busca el registro más reciente para la IP dada en la tabla de AbuseIPDB.
// Devuelve (nil, nil) si no existe.
//
// TODO: ajustar nombre de tabla y columnas al schema real.
func (r *AbuseIPDBRepository) FindByIP(ip string) (*domain.ThreatIntelRecord, error) {
	const query = `
		SELECT ip, country, is_tor, domain, first_seen, last_checked,
		       abuse_score, total_reports
		FROM threat_intel_abuseipdb
		WHERE ip = ?
		LIMIT 1`

	row := r.db.QueryRow(query, ip)

	rec := &domain.ThreatIntelRecord{}
	err := row.Scan(
		&rec.IP,
		&rec.Country,
		&rec.IsTor,
		&rec.Domain,
		&rec.FirstSeen,
		&rec.LastChecked,
		&rec.AbuseScore,
		&rec.TotalReports,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return rec, nil
}

// SaveOrUpdate inserta o actualiza el registro para la IP dada en la tabla de AbuseIPDB.
//
// TODO: ajustar nombre de tabla y columnas al schema real.
func (r *AbuseIPDBRepository) SaveOrUpdate(rec domain.ThreatIntelRecord) error {
	const query = `
		INSERT INTO threat_intel_abuseipdb
			(ip, country, is_tor, domain, first_seen, last_checked, abuse_score, total_reports)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (ip) DO UPDATE SET
			country      = EXCLUDED.country,
			is_tor       = EXCLUDED.is_tor,
			domain       = EXCLUDED.domain,
			last_checked = EXCLUDED.last_checked,
			abuse_score  = EXCLUDED.abuse_score,
			total_reports = EXCLUDED.total_reports`
	fmt.Printf("Saving record for IP %s: %+v\n", rec.IP, rec) // --- IGNORE ---
	_, err := r.db.Exec(query,
		rec.IP,
		rec.Country,
		rec.IsTor,
		rec.Domain,
		rec.FirstSeen,
		rec.LastChecked,
		rec.AbuseScore,
		rec.TotalReports,
	)
	return err
}
