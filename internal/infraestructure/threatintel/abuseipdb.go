package threatintel

import (
	"encoding/json"
	"io"
	"net/http"
	"time"

	"denethome/internal/components/trafficanalyser/templatemethod"
	"denethome/internal/domain"
)

var _ templatemethod.IPThreatProcessor = (*AbuseIPDBProcessor)(nil)

// AbuseIPDBProcessor implementa IPThreatProcessor usando la API de AbuseIPDB.
// Embebe baseThreatProcessor, heredando el Template Method y todos los helpers.
// Sólo implementa la operación abstracta queryExternalAPI.
type AbuseIPDBProcessor struct {
	templatemethod.BaseThreatProcessor
}

// abuseIPDBResponse estructura la respuesta de la API
type abuseIPDBResponse struct {
	Data struct {
		IPAddress    string `json:"ipAddress"`
		AbuseScore   int    `json:"abuseConfidenceScore"`
		CountryCode  string `json:"countryCode"`
		IsTor        bool   `json:"isTor"`
		TotalReports int    `json:"totalReports"`
		Domain       string `json:"domain"`
	} `json:"data"`
}

// NewAbuseIPDBProcessor construye un AbuseIPDBProcessor listo para usar.
//
//   - localNet:   Red local de la máquina, usada para identificar la IP externa del flujo.
//   - repo:       Repositorio de persistencia para AbuseIPDB (apunta a su propia tabla).
//   - memTTL:     TTL de la cache en memoria.
//   - dbRenewTTL: Tiempo tras el cual un registro en BD se considera obsoleto y
//     se vuelve a consultar la API.
//   - url:        URL base de la API de AbuseIPDB (ej. "https://api.abuseipdb.com/api/v2/check").
//   - apiKey:     Clave de la API de AbuseIPDB.
func NewAbuseIPDBProcessor(
	localNet string,
	repo domain.ThreatIntelRepository,
	memTTL time.Duration,
	dbRenewTTL time.Duration,
	apiKey string,
) *AbuseIPDBProcessor {
	p := &AbuseIPDBProcessor{
		BaseThreatProcessor: templatemethod.NewBase(templatemethod.Config{
			Name:        "ABUSEIPDB",
			LocalNet:    localNet,
			MemCacheTTL: memTTL,
			DbRenewTTL:  dbRenewTTL,
			Repo:        repo,
			APIKey:      apiKey,
		}, nil),
	}
	p.SetQuerier(p)
	return p
}

// QueryExternalAPI consulta la API de AbuseIPDB para la IP dada.
// Devuelve (record, nil) si tiene éxito o (nil, error) en caso contrario.
//
// TODO: implementar llamada HTTP real a https://api.abuseipdb.com/api/v2/check
func (a *AbuseIPDBProcessor) QueryExternalAPI(ip string) (*domain.ThreatIntelRecord, bool, error) {
	req, err := http.NewRequest("GET", "https://api.abuseipdb.com/api/v2/check", nil)
	if err != nil {
		return nil, false, err
	}

	q := req.URL.Query()
	q.Add("ipAddress", ip)
	q.Add("maxAgeInDays", "90")
	req.URL.RawQuery = q.Encode()

	req.Header.Set("Key", a.APIKey())
	req.Header.Set("Accept", "application/json")

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, false, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, false, err
	}

	var apiResp abuseIPDBResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, false, err
	}

	isDangerous := apiResp.Data.AbuseScore >= 50 || apiResp.Data.TotalReports >= 150

	return &domain.ThreatIntelRecord{
		AbuseScore:   apiResp.Data.AbuseScore,
		Country:      apiResp.Data.CountryCode,
		IsTor:        apiResp.Data.IsTor,
		TotalReports: apiResp.Data.TotalReports,
		Domain:       apiResp.Data.Domain,
	}, isDangerous, nil
}
