package sqlite

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"denethome/internal/domain"
)

var _ domain.ThreatIntelRepository = (*NeutrinoRepository)(nil)

type NeutrinoRepository struct {
	db *sql.DB
}

func NewNeutrinoRepository(db *sql.DB) *NeutrinoRepository {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS threat_intel_neutrino (
		ip                    TEXT PRIMARY KEY,
		country               TEXT,
		is_tor                BOOLEAN DEFAULT FALSE,
		first_seen            DATETIME,
		last_checked          DATETIME,
		neutrino_is_listed    BOOLEAN DEFAULT FALSE,
		neutrino_is_bot       BOOLEAN DEFAULT FALSE,
		neutrino_is_exploit_bot BOOLEAN DEFAULT FALSE,
		neutrino_is_proxy     BOOLEAN DEFAULT FALSE,
		neutrino_is_spam_bot  BOOLEAN DEFAULT FALSE,
		neutrino_is_spider    BOOLEAN DEFAULT FALSE,
		neutrino_is_spyware   BOOLEAN DEFAULT FALSE,
		neutrino_is_malware   BOOLEAN DEFAULT FALSE,
		neutrino_is_vpn       BOOLEAN DEFAULT FALSE,
		neutrino_is_dshield   BOOLEAN DEFAULT FALSE,
		neutrino_is_hijacked  BOOLEAN DEFAULT FALSE,
		neutrino_list_count   INTEGER DEFAULT 0,
		neutrino_last_seen    DATETIME,
		neutrino_blocklists   TEXT,
		neutrino_cidr         TEXT
	)`)
	if err != nil {
		panic(fmt.Sprintf("error creando tabla threat_intel_neutrino: %v", err))
	}
	return &NeutrinoRepository{db: db}
}

func (r *NeutrinoRepository) FindByIP(ip string) (*domain.ThreatIntelRecord, error) {
	const query = `
		SELECT ip, country, is_tor, first_seen, last_checked,
		       neutrino_is_listed, neutrino_is_bot, neutrino_is_exploit_bot,
		       neutrino_is_proxy, neutrino_is_spam_bot, neutrino_is_spider,
		       neutrino_is_spyware, neutrino_is_malware, neutrino_is_vpn,
		       neutrino_is_dshield, neutrino_is_hijacked, neutrino_list_count,
		       neutrino_last_seen, neutrino_blocklists, neutrino_cidr
		FROM threat_intel_neutrino
		WHERE ip = ?
		LIMIT 1`

	row := r.db.QueryRow(query, ip)

	rec := &domain.ThreatIntelRecord{}
	var neutrinoLastSeen sql.NullTime
	var blocklistsRaw string

	err := row.Scan(
		&rec.IP,
		&rec.Country,
		&rec.IsTor,
		&rec.FirstSeen,
		&rec.LastChecked,
		&rec.NeutrinoIsListed,
		&rec.NeutrinoIsBot,
		&rec.NeutrinoIsExploitBot,
		&rec.NeutrinoIsProxy,
		&rec.NeutrinoIsSpamBot,
		&rec.NeutrinoIsSpider,
		&rec.NeutrinoIsSpyware,
		&rec.NeutrinoIsMalware,
		&rec.NeutrinoIsVPN,
		&rec.NeutrinoIsDShield,
		&rec.NeutrinoIsHijacked,
		&rec.NeutrinoListCount,
		&neutrinoLastSeen,
		&blocklistsRaw,
		&rec.NeutrinoCIDR,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	if neutrinoLastSeen.Valid {
		rec.NeutrinoLastSeen = neutrinoLastSeen.Time
	}
	rec.NeutrinoBlocklists = splitBlocklists(blocklistsRaw)

	return rec, nil
}

func (r *NeutrinoRepository) SaveOrUpdate(rec domain.ThreatIntelRecord) error {
	const query = `
		INSERT INTO threat_intel_neutrino (
			ip, country, is_tor, first_seen, last_checked,
			neutrino_is_listed, neutrino_is_bot, neutrino_is_exploit_bot,
			neutrino_is_proxy, neutrino_is_spam_bot, neutrino_is_spider,
			neutrino_is_spyware, neutrino_is_malware, neutrino_is_vpn,
			neutrino_is_dshield, neutrino_is_hijacked, neutrino_list_count,
			neutrino_last_seen, neutrino_blocklists, neutrino_cidr
		) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT (ip) DO UPDATE SET
			country               = EXCLUDED.country,
			is_tor                = EXCLUDED.is_tor,
			last_checked          = EXCLUDED.last_checked,
			neutrino_is_listed    = EXCLUDED.neutrino_is_listed,
			neutrino_is_bot       = EXCLUDED.neutrino_is_bot,
			neutrino_is_exploit_bot = EXCLUDED.neutrino_is_exploit_bot,
			neutrino_is_proxy     = EXCLUDED.neutrino_is_proxy,
			neutrino_is_spam_bot  = EXCLUDED.neutrino_is_spam_bot,
			neutrino_is_spider    = EXCLUDED.neutrino_is_spider,
			neutrino_is_spyware   = EXCLUDED.neutrino_is_spyware,
			neutrino_is_malware   = EXCLUDED.neutrino_is_malware,
			neutrino_is_vpn       = EXCLUDED.neutrino_is_vpn,
			neutrino_is_dshield   = EXCLUDED.neutrino_is_dshield,
			neutrino_is_hijacked  = EXCLUDED.neutrino_is_hijacked,
			neutrino_list_count   = EXCLUDED.neutrino_list_count,
			neutrino_last_seen    = EXCLUDED.neutrino_last_seen,
			neutrino_blocklists   = EXCLUDED.neutrino_blocklists,
			neutrino_cidr         = EXCLUDED.neutrino_cidr`

	var neutrinoLastSeen interface{}
	if !rec.NeutrinoLastSeen.IsZero() {
		neutrinoLastSeen = rec.NeutrinoLastSeen.UTC().Format(time.RFC3339)
	}

	_, err := r.db.Exec(query,
		rec.IP,
		rec.Country,
		rec.IsTor,
		rec.FirstSeen,
		rec.LastChecked,
		rec.NeutrinoIsListed,
		rec.NeutrinoIsBot,
		rec.NeutrinoIsExploitBot,
		rec.NeutrinoIsProxy,
		rec.NeutrinoIsSpamBot,
		rec.NeutrinoIsSpider,
		rec.NeutrinoIsSpyware,
		rec.NeutrinoIsMalware,
		rec.NeutrinoIsVPN,
		rec.NeutrinoIsDShield,
		rec.NeutrinoIsHijacked,
		rec.NeutrinoListCount,
		neutrinoLastSeen,
		joinBlocklists(rec.NeutrinoBlocklists),
		rec.NeutrinoCIDR,
	)
	return err
}

// ── helpers ────────────────────────────────────────────────────────────────

// joinBlocklists serializa []string → "tor,bot,proxy" para guardar en TEXT.
func joinBlocklists(bl []string) string {
	return strings.Join(bl, ",")
}

// splitBlocklists deserializa "tor,bot,proxy" → []string.
// Devuelve slice vacío si la cadena está vacía.
func splitBlocklists(raw string) []string {
	if raw == "" {
		return []string{}
	}
	return strings.Split(raw, ",")
}
