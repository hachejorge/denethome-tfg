package handlers

import (
	"encoding/json"
	"math"
	"net/http"
	"sort"
	"strconv"

	"denethome/internal/domain"
)

type ThreatHandler struct {
	repo domain.ThreatIntelQueryRepository
}

func NewThreatHandler(repo domain.ThreatIntelQueryRepository) *ThreatHandler {
	return &ThreatHandler{repo: repo}
}

type threatResponse struct {
	IP           string  `json:"ip"`
	RiskScore    int     `json:"riskScore"`
	Domain       *string `json:"domain,omitempty"`
	Country      *string `json:"country,omitempty"`
	AbuseScore   *int    `json:"abuseScore,omitempty"`
	TotalReports *int    `json:"totalReports,omitempty"`
	Reputation   *int    `json:"reputation,omitempty"`
	Malicious    *int    `json:"malicious,omitempty"`
	Suspicious   *int    `json:"suspicious,omitempty"`
	Harmless     *int    `json:"harmless,omitempty"`
	Undetected   *int    `json:"undetected,omitempty"`
	IsMalware    bool    `json:"isMalware"`
	IsExploitBot bool    `json:"isExploitBot"`
	IsHijacked   bool    `json:"isHijacked"`
	IsSpyware    bool    `json:"isSpyware"`
	IsSpamBot    bool    `json:"isSpamBot"`
	IsBot        bool    `json:"isBot"`
	IsProxy      bool    `json:"isProxy"`
	IsVpn        bool    `json:"isVpn"`
	IsDShield    bool    `json:"isDShield"`
	IsSpider     bool    `json:"isSpider"`
	IsTor        bool    `json:"isTor"`
}

func buildResponse(ip string, risk int, abuse, vt, neutrino *domain.ThreatIntelRecord) threatResponse {
	resp := threatResponse{
		IP:        ip,
		RiskScore: risk,
	}

	if abuse != nil {
		resp.Domain = strPtr(abuse.Domain)
		resp.Country = strPtr(abuse.Country)
		resp.AbuseScore = intPtr(abuse.AbuseScore)
		resp.TotalReports = intPtr(abuse.TotalReports)
		resp.IsTor = abuse.IsTor
	}

	if vt != nil {
		if resp.Country == nil {
			resp.Country = strPtr(vt.Country)
		}
		resp.Reputation = intPtr(vt.Reputation)
		resp.Malicious = intPtr(vt.Malicious)
		resp.Suspicious = intPtr(vt.Suspicious)
		resp.Harmless = intPtr(vt.Harmless)
		resp.Undetected = intPtr(vt.Undetected)
	}

	if neutrino != nil {
		if resp.Country == nil {
			resp.Country = strPtr(neutrino.Country)
		}
		resp.IsMalware = neutrino.NeutrinoIsMalware
		resp.IsExploitBot = neutrino.NeutrinoIsExploitBot
		resp.IsHijacked = neutrino.NeutrinoIsHijacked
		resp.IsSpyware = neutrino.NeutrinoIsSpyware
		resp.IsSpamBot = neutrino.NeutrinoIsSpamBot
		resp.IsBot = neutrino.NeutrinoIsBot
		resp.IsProxy = neutrino.NeutrinoIsProxy
		resp.IsVpn = neutrino.NeutrinoIsVPN
		resp.IsDShield = neutrino.NeutrinoIsDShield
		resp.IsSpider = neutrino.NeutrinoIsSpider
		if !resp.IsTor {
			resp.IsTor = neutrino.IsTor
		}
	}

	return resp
}

func (h *ThreatHandler) GetThreats(w http.ResponseWriter, r *http.Request) {
	page := 1
	limit := 30

	if p := r.URL.Query().Get("page"); p != "" {
		if v, err := strconv.Atoi(p); err == nil && v > 0 {
			page = v
		}
	}
	if l := r.URL.Query().Get("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v > 0 {
			limit = v
		}
	}

	ips, err := h.repo.GetActiveIPs(12)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Construye TODOS los resultados primero
	var allResults []threatResponse
	for _, ip := range ips {
		abuse, _ := h.repo.FindAbuseByIP(ip)
		vt, _ := h.repo.FindVirusTotalByIP(ip)
		neutrino, _ := h.repo.FindNeutrinoByIP(ip)

		if abuse == nil && vt == nil && neutrino == nil {
			continue
		}

		risk := domain.CalculateRisk(abuse, vt, neutrino)
		allResults = append(allResults, buildResponse(ip, int(risk), abuse, vt, neutrino))
	}

	// Ordena de mayor a menor riesgo
	sort.Slice(allResults, func(i, j int) bool {
		return allResults[i].RiskScore > allResults[j].RiskScore
	})

	// Calcula stats globales (siempre sobre el total)
	total := len(allResults)
	var sumRisk int
	var criticalCount int
	for _, r := range allResults {
		sumRisk += r.RiskScore
		if r.RiskScore > 80 {
			criticalCount++
		}
	}
	avgRisk := 0
	if total > 0 {
		avgRisk = sumRisk / total
	}

	// Pagina después de ordenar
	totalPages := int(math.Ceil(float64(total) / float64(limit)))
	start := (page - 1) * limit
	end := start + limit
	if start > total {
		start = total
	}
	if end > total {
		end = total
	}
	pageData := allResults[start:end]

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"data":          pageData,
		"total":         total,
		"avgRisk":       avgRisk,
		"criticalCount": criticalCount,
		"page":          page,
		"limit":         limit,
		"totalPages":    totalPages,
	})
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func intPtr(i int) *int { return &i }

func (h *ThreatHandler) GetThreatsSummary(w http.ResponseWriter, r *http.Request) {
	summary, err := h.repo.GetThreatsSummary(12)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(summary)
}
