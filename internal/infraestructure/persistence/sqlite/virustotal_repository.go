package sqlite

import (
	"database/sql"
	"fmt"

	"denethome/internal/domain"
)

var _ domain.ThreatIntelRepository = (*VirusTotalRepository)(nil)

// VirusTotalRepository implementa domain.ThreatIntelRepository para la tabla
// específica de VirusTotal.
type VirusTotalRepository struct {
	db *sql.DB
}

// NewVirusTotalRepository construye el repositorio con la conexión DB proporcionada.
func NewVirusTotalRepository(db *sql.DB) *VirusTotalRepository {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS threat_intel_virustotal (
		ip            TEXT PRIMARY KEY,
		country       TEXT,
		asn           INTEGER DEFAULT 0,
		as_owner      TEXT,
		network       TEXT,
		malicious     INTEGER DEFAULT 0,
		suspicious    INTEGER DEFAULT 0,
		harmless      INTEGER DEFAULT 0,
		undetected    INTEGER DEFAULT 0,
		reputation    INTEGER DEFAULT 0,
		last_analysis DATETIME,
		last_checked  DATETIME
	)`)
	if err != nil {
		panic(fmt.Sprintf("error creando tabla threat_intel_virustotal: %v", err))
	}
	return &VirusTotalRepository{db: db}
}

// FindByIP busca el registro más reciente para la IP dada en la tabla de VirusTotal.
// Devuelve (nil, nil) si no existe.
func (r *VirusTotalRepository) FindByIP(ip string) (*domain.ThreatIntelRecord, error) {
	const query = `
		SELECT ip, country, asn, as_owner, network,
		       malicious, suspicious, harmless, undetected, reputation,
		       last_analysis, last_checked
		FROM threat_intel_virustotal
		WHERE ip = ?
		LIMIT 1`

	row := r.db.QueryRow(query, ip)
	rec := &domain.ThreatIntelRecord{}
	err := row.Scan(
		&rec.IP,
		&rec.Country,
		&rec.ASN,
		&rec.ASOwner,
		&rec.Network,
		&rec.Malicious,
		&rec.Suspicious,
		&rec.Harmless,
		&rec.Undetected,
		&rec.Reputation,
		&rec.LastAnalysis,
		&rec.LastChecked,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return rec, nil
}

// SaveOrUpdate inserta o actualiza el registro para la IP dada en la tabla de VirusTotal.
func (r *VirusTotalRepository) SaveOrUpdate(rec domain.ThreatIntelRecord) error {
	const query = `
		INSERT INTO threat_intel_virustotal
			(ip, country, asn, as_owner, network,
			 malicious, suspicious, harmless, undetected, reputation,
			 last_analysis, last_checked)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (ip) DO UPDATE SET
			country       = EXCLUDED.country,
			asn           = EXCLUDED.asn,
			as_owner      = EXCLUDED.as_owner,
			network       = EXCLUDED.network,
			malicious     = EXCLUDED.malicious,
			suspicious    = EXCLUDED.suspicious,
			harmless      = EXCLUDED.harmless,
			undetected    = EXCLUDED.undetected,
			reputation    = EXCLUDED.reputation,
			last_analysis = EXCLUDED.last_analysis,
			last_checked  = EXCLUDED.last_checked`

	_, err := r.db.Exec(query,
		rec.IP,
		rec.Country,
		rec.ASN,
		rec.ASOwner,
		rec.Network,
		rec.Malicious,
		rec.Suspicious,
		rec.Harmless,
		rec.Undetected,
		rec.Reputation,
		rec.LastAnalysis,
		rec.LastChecked,
	)
	return err
}
