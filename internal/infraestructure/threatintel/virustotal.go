package threatintel

import (
	"context"
	"fmt"
	"time"

	vt "github.com/VirusTotal/vt-go"

	"denethome/internal/components/trafficanalyser/templatemethod"
	"denethome/internal/domain"
)

var _ templatemethod.IPThreatProcessor = (*VirusTotalProcessor)(nil)

// VirusTotalProcessor implementa IPThreatProcessor usando el SDK oficial de VirusTotal.
// Embebe BaseThreatProcessor, heredando el Template Method y todos los helpers.
// Gestiona internamente el rate limiting de la API gratuita (4 req/min, 500/día).
type VirusTotalProcessor struct {
	templatemethod.BaseThreatProcessor
	client      *vt.Client
	rateLimiter *vtRateLimiter
}

// NewVirusTotalProcessor construye un VirusTotalProcessor listo para usar.
//
//   - localNet:   Red local de la máquina, usada para identificar la IP externa del flujo.
//   - repo:       Repositorio de persistencia para VirusTotal (apunta a su propia tabla).
//   - memTTL:     TTL de la caché en memoria.
//   - dbRenewTTL: Tiempo tras el cual un registro en BD se considera obsoleto y
//     se vuelve a consultar la API.
//   - apiKey:     Clave de la API de VirusTotal.
//
// Nota: la URL base no se necesita; el SDK de vt-go la gestiona internamente.
func NewVirusTotalProcessor(
	localNet string,
	repo domain.ThreatIntelRepository,
	memTTL time.Duration,
	dbRenewTTL time.Duration,
	apiKey string,
) *VirusTotalProcessor {
	p := &VirusTotalProcessor{
		BaseThreatProcessor: templatemethod.NewBase(templatemethod.Config{
			Name:        "VIRUSTOTAL",
			LocalNet:    localNet,
			MemCacheTTL: memTTL,
			DbRenewTTL:  dbRenewTTL,
			Repo:        repo,
			APIKey:      apiKey,
		}, nil),
		client:      vt.NewClient(apiKey),
		rateLimiter: newVTRateLimiter(),
	}
	p.SetQuerier(p)
	return p
}

// QueryExternalAPI consulta la API v3 de VirusTotal para la IP dada usando el SDK oficial.
// Respeta los límites de la API gratuita: 4 req/min y 500 req/día.
// Devuelve ErrDailyLimitExceeded si se agota el cupo diario.
func (v *VirusTotalProcessor) QueryExternalAPI(ip string) (*domain.ThreatIntelRecord, bool, error) {
	// Esperar turno respetando ambos rate limits.
	if err := v.rateLimiter.Wait(context.Background()); err != nil {
		return nil, false, fmt.Errorf("virustotal rate limiter: %w", err)
	}

	obj, err := v.client.GetObject(vt.URL("ip_addresses/%s", ip))
	if err != nil {
		return nil, false, fmt.Errorf("virustotal GetObject: %w", err)
	}

	// --- Extraer atributos usando los helpers tipados del SDK ---

	country, _ := obj.GetString("country")
	asOwner, _ := obj.GetString("as_owner")
	network, _ := obj.GetString("network")

	// asn llega como int64 en la API (ej. 3352).
	asn, _ := obj.GetInt64("asn")

	reputation, _ := obj.GetInt64("reputation")

	lastAnalysis, _ := obj.GetTime("last_analysis_date")

	// last_analysis_stats es un objeto anidado; el SDK lo expone como Context.
	malicious, _ := obj.GetInt64("last_analysis_stats.malicious")
	suspicious, _ := obj.GetInt64("last_analysis_stats.suspicious")
	harmless, _ := obj.GetInt64("last_analysis_stats.harmless")
	undetected, _ := obj.GetInt64("last_analysis_stats.undetected")

	isDangerous := malicious > 0 || suspicious > 5

	return &domain.ThreatIntelRecord{
		IP:           ip,
		Country:      country,
		ASN:          int(asn),
		ASOwner:      asOwner,
		Network:      network,
		Malicious:    int(malicious),
		Suspicious:   int(suspicious),
		Harmless:     int(harmless),
		Undetected:   int(undetected),
		Reputation:   int(reputation),
		LastAnalysis: lastAnalysis,
	}, isDangerous, nil
}
