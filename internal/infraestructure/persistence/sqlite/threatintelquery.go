// infrastructure/persistence/sqlite/threat_query_repository.go

package sqlite

import (
	"database/sql"
	"denethome/internal/domain"
	"sort"
	"time"
)

var _ domain.ThreatIntelQueryRepository = (*ThreatQueryRepository)(nil)

type ThreatQueryRepository struct {
	db *sql.DB
}

func NewThreatQueryRepository(db *sql.DB) *ThreatQueryRepository {
	return &ThreatQueryRepository{db: db}
}

func (r *ThreatQueryRepository) GetActiveIPs(sinceHours int) ([]string, error) {
	since := time.Now().Add(-time.Duration(sinceHours) * time.Hour)
	rows, err := r.db.Query(`
        SELECT ip FROM threat_intel_abuseipdb WHERE last_checked >= ?
        UNION
        SELECT ip FROM threat_intel_virustotal WHERE last_checked >= ?
        UNION
        SELECT ip FROM threat_intel_neutrino WHERE last_checked >= ?
    `, since, since, since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ips []string
	for rows.Next() {
		var ip string
		if err := rows.Scan(&ip); err != nil {
			return nil, err
		}
		ips = append(ips, ip)
	}
	return ips, nil
}

func (r *ThreatQueryRepository) FindAbuseByIP(ip string) (*domain.ThreatIntelRecord, error) {
	row := r.db.QueryRow(`
        SELECT ip, country, is_tor, domain, first_seen, last_checked, abuse_score, total_reports
        FROM threat_intel_abuseipdb WHERE ip = ?`, ip)

	rec := &domain.ThreatIntelRecord{}
	err := row.Scan(&rec.IP, &rec.Country, &rec.IsTor, &rec.Domain,
		&rec.FirstSeen, &rec.LastChecked, &rec.AbuseScore, &rec.TotalReports)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return rec, err
}

func (r *ThreatQueryRepository) FindVirusTotalByIP(ip string) (*domain.ThreatIntelRecord, error) {
	row := r.db.QueryRow(`
        SELECT ip, country, malicious, suspicious, harmless, undetected, reputation, last_checked
        FROM threat_intel_virustotal WHERE ip = ?`, ip)

	rec := &domain.ThreatIntelRecord{}
	err := row.Scan(&rec.IP, &rec.Country, &rec.Malicious, &rec.Suspicious,
		&rec.Harmless, &rec.Undetected, &rec.Reputation, &rec.LastChecked)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return rec, err
}

func (r *ThreatQueryRepository) FindNeutrinoByIP(ip string) (*domain.ThreatIntelRecord, error) {
	row := r.db.QueryRow(`
        SELECT ip, country, is_tor, neutrino_is_malware, neutrino_is_exploit_bot,
               neutrino_is_hijacked, neutrino_is_spyware, neutrino_is_spam_bot,
               neutrino_is_bot, neutrino_is_proxy, neutrino_is_vpn,
               neutrino_is_dshield, neutrino_is_spider, neutrino_is_listed,
               neutrino_list_count, neutrino_last_seen, last_checked
        FROM threat_intel_neutrino WHERE ip = ?`, ip)

	rec := &domain.ThreatIntelRecord{}
	var lastSeen sql.NullTime
	err := row.Scan(&rec.IP, &rec.Country, &rec.IsTor,
		&rec.NeutrinoIsMalware, &rec.NeutrinoIsExploitBot, &rec.NeutrinoIsHijacked,
		&rec.NeutrinoIsSpyware, &rec.NeutrinoIsSpamBot, &rec.NeutrinoIsBot,
		&rec.NeutrinoIsProxy, &rec.NeutrinoIsVPN, &rec.NeutrinoIsDShield,
		&rec.NeutrinoIsSpider, &rec.NeutrinoIsListed, &rec.NeutrinoListCount,
		&lastSeen, &rec.LastChecked)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if lastSeen.Valid {
		rec.NeutrinoLastSeen = lastSeen.Time
	}
	return rec, err
}

func (r *ThreatQueryRepository) GetThreatsSummary(sinceHours int) (*domain.ThreatsSummary, error) {
	ips, err := r.GetActiveIPs(sinceHours)
	if err != nil {
		return nil, err
	}

	summary := &domain.ThreatsSummary{}
	summary.TotalIPs = len(ips)

	domainCount := map[string]int{}
	countryCount := map[string]int{}
	var totalRisk float64

	for _, ip := range ips {
		abuse, _ := r.FindAbuseByIP(ip)
		vt, _ := r.FindVirusTotalByIP(ip)
		neutrino, _ := r.FindNeutrinoByIP(ip)

		if abuse == nil && vt == nil && neutrino == nil {
			continue
		}

		risk := domain.CalculateRisk(abuse, vt, neutrino)
		totalRisk += risk

		switch {
		case risk <= 20:
			summary.RiskDistribution.Low++
		case risk <= 40:
			summary.RiskDistribution.Suspicious++
		case risk <= 60:
			summary.RiskDistribution.Medium++
		case risk <= 80:
			summary.RiskDistribution.High++
		default:
			summary.RiskDistribution.Critical++
		}

		if risk > 80 {
			summary.CriticalIPs++
		}

		// Dominio
		var domain string
		if abuse != nil && abuse.Domain != "" {
			domain = abuse.Domain
		}
		if domain != "" {
			domainCount[domain]++
		}

		// País
		var country string
		if abuse != nil && abuse.Country != "" {
			country = abuse.Country
		} else if vt != nil && vt.Country != "" {
			country = vt.Country
		} else if neutrino != nil && neutrino.Country != "" {
			country = neutrino.Country
		}
		if country != "" {
			countryCount[country]++
		}
	}

	if summary.TotalIPs > 0 {
		summary.AvgRisk = int(totalRisk / float64(summary.TotalIPs))
	}

	summary.TopDomains = topN(domainCount, 5)
	summary.TopCountries = topN(countryCount, 5)

	return summary, nil
}

func topN(m map[string]int, n int) []domain.RankedEntry {
	type kv struct {
		Key   string
		Value int
	}
	var sorted []kv
	for k, v := range m {
		sorted = append(sorted, kv{k, v})
	}
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Value > sorted[j].Value
	})
	if len(sorted) > n {
		sorted = sorted[:n]
	}
	result := make([]domain.RankedEntry, len(sorted))
	for i, kv := range sorted {
		result[i] = domain.RankedEntry{Name: kv.Key, Count: kv.Value}
	}
	return result
}
