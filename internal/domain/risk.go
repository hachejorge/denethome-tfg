// domain/risk.go
package domain

import (
	"math"
	"time"
)

type ThreatSummary struct {
	IP           string
	RiskScore    float64
	Domain       string
	Country      string
	AbuseScore   *float64
	TotalReports *int
	Reputation   *int
	Malicious    *int
	Suspicious   *int
	Harmless     *int
	Undetected   *int
	IsMalware    bool
	IsExploitBot bool
	IsHijacked   bool
	IsSpyware    bool
	IsSpamBot    bool
	IsBot        bool
	IsProxy      bool
	IsVPN        bool
	IsDShield    bool
	IsSpider     bool
	IsTor        bool
}

type ThreatsSummary struct {
	TotalIPs         int              `json:"totalIPs"`
	AvgRisk          int              `json:"avgRisk"`
	CriticalIPs      int              `json:"criticalIPs"`
	RiskDistribution RiskDistribution `json:"riskDistribution"`
	TopDomains       []RankedEntry    `json:"topDomains"`
	TopCountries     []RankedEntry    `json:"topCountries"`
}

type RiskDistribution struct {
	Low        int `json:"low"`
	Suspicious int `json:"suspicious"`
	Medium     int `json:"medium"`
	High       int `json:"high"`
	Critical   int `json:"critical"`
}

type RankedEntry struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// ── AbuseIPDB ────────────────────────────────────────────────────────────────

func calcAbuseScore(rec *ThreatIntelRecord) (float64, bool) {
	if rec == nil {
		return 0, false
	}
	k := 0.05
	reportNorm := 100 * (1 - math.Exp(-k*float64(rec.TotalReports)))
	score := 0.7*float64(rec.AbuseScore) + 0.3*reportNorm
	return clamp(score), true
}

// ── VirusTotal ───────────────────────────────────────────────────────────────

func calcVirusTotalScore(rec *ThreatIntelRecord) (float64, bool) {
	if rec == nil {
		return 0, false
	}
	total := float64(rec.Malicious + rec.Suspicious + rec.Harmless + rec.Undetected)
	var detectionsScore float64
	if total > 0 {
		detectionsScore = 100 * (float64(rec.Malicious) + 0.5*float64(rec.Suspicious)) / total
	}
	repNorm := (100 - float64(rec.Reputation)) / 2
	score := 0.6*detectionsScore + 0.4*repNorm
	return clamp(score), true
}

// ── Neutrino ─────────────────────────────────────────────────────────────────

func calcNeutrinoScore(rec *ThreatIntelRecord, daysSinceLastSeen float64) (float64, bool) {
	if rec == nil {
		return 0, false
	}

	type flag struct {
		active bool
		weight float64
	}
	flags := []flag{
		{rec.NeutrinoIsMalware, 100},
		{rec.NeutrinoIsExploitBot, 95},
		{rec.NeutrinoIsHijacked, 90},
		{rec.NeutrinoIsSpyware, 90},
		{rec.NeutrinoIsSpamBot, 70},
		{rec.NeutrinoIsBot, 60},
		{rec.NeutrinoIsDShield, 60},
		{rec.NeutrinoIsProxy, 50},
		{rec.NeutrinoIsSpider, 40},
		{rec.NeutrinoIsVPN, 20},
	}

	var maxSeverity float64
	for _, f := range flags {
		if f.active && f.weight > maxSeverity {
			maxSeverity = f.weight
		}
	}

	listedScore := 0.0
	if rec.NeutrinoIsListed {
		listedScore = 20
	}
	listScore := 40 * (1 - math.Exp(-0.15*float64(rec.NeutrinoListCount)))
	recencyFactor := math.Exp(-0.05 * daysSinceLastSeen)
	recencyScore := 30 * recencyFactor

	score := 0.5*maxSeverity + 0.2*listScore + 0.2*recencyScore + 0.1*listedScore

	if rec.NeutrinoIsMalware || rec.NeutrinoIsExploitBot || rec.NeutrinoIsHijacked {
		if score < 85 {
			score = 85
		}
	}
	return clamp(score), true
}

// ── Total ─────────────────────────────────────────────────────────────────────

func CalculateRisk(abuse, vt, neutrino *ThreatIntelRecord) float64 {
	var daysSinceLastSeen float64
	if neutrino != nil && !neutrino.NeutrinoLastSeen.IsZero() {
		daysSinceLastSeen = time.Since(neutrino.NeutrinoLastSeen).Hours() / 24
	}

	sAbuse, hasAbuse := calcAbuseScore(abuse)
	sVT, hasVT := calcVirusTotalScore(vt)
	sNeutrino, hasNeutrino := calcNeutrinoScore(neutrino, daysSinceLastSeen)

	scores := []float64{}
	if hasAbuse {
		scores = append(scores, sAbuse)
	}
	if hasVT {
		scores = append(scores, sVT)
	}
	if hasNeutrino {
		scores = append(scores, sNeutrino)
	}

	if len(scores) == 0 {
		return 0
	}
	total := 0.0
	for _, s := range scores {
		total += s
	}
	return clamp(total / float64(len(scores)))
}

func clamp(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}
