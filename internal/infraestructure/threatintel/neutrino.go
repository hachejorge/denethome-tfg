package threatintel

import (
	"fmt"
	"net/url"
	"time"

	"denethome/internal/components/trafficanalyser/templatemethod"
	"denethome/internal/domain"
	neutrinoclient "neutrino_api_client_go/pkg"
)

var _ templatemethod.IPThreatProcessor = (*NeutrinoProcessor)(nil)

// NeutrinoProcessor implementa IPThreatProcessor usando la API ip-blocklist de Neutrino.
// Embebe BaseThreatProcessor, heredando el Template Method y todos los helpers.
// Sólo implementa la operación abstracta QueryExternalAPI.
type NeutrinoProcessor struct {
	templatemethod.BaseThreatProcessor
	userID string
}

// NewNeutrinoProcessor construye un NeutrinoProcessor listo para usar.
//
//   - localNet:   Red local de la máquina, usada para identificar la IP externa del flujo.
//   - repo:       Repositorio de persistencia para Neutrino (apunta a su propia tabla).
//   - memTTL:     TTL de la cache en memoria.
//   - dbRenewTTL: Tiempo tras el cual un registro en BD se considera obsoleto y
//     se vuelve a consultar la API.
//   - apiKey:     Clave de la API de Neutrino.
//   - userID:     User-ID requerido por Neutrino junto con el API key.
func NewNeutrinoProcessor(
	localNet string,
	repo domain.ThreatIntelRepository,
	memTTL time.Duration,
	dbRenewTTL time.Duration,
	apiKey string,
	userID string,
) *NeutrinoProcessor {
	p := &NeutrinoProcessor{
		BaseThreatProcessor: templatemethod.NewBase(templatemethod.Config{
			Name:        "NEUTRINO",
			LocalNet:    localNet,
			MemCacheTTL: memTTL,
			DbRenewTTL:  dbRenewTTL,
			Repo:        repo,
			APIKey:      apiKey,
		}, nil),
		userID: userID,
	}
	p.SetQuerier(p)
	return p
}

// QueryExternalAPI consulta la API ip-blocklist de Neutrino para la IP dada.
// Devuelve (record, nil) si tiene éxito o (nil, error) en caso contrario.
func (n *NeutrinoProcessor) QueryExternalAPI(ip string) (*domain.ThreatIntelRecord, bool, error) {
	params := make(url.Values, 2)
	params.Add("ip", ip)
	params.Add("vpn-lookup", "true")

	client := neutrinoclient.NewNeutrinoAPIClient(n.userID, n.APIKey())
	response := client.IPBlocklist(params)
	if !response.IsOK() {
		return nil, false, fmt.Errorf("neutrino ip-blocklist: %s (code %d, http %d)",
			stringVal(response.ErrorMessage),
			intVal(response.ErrorCode),
			response.HttpStatusCode,
		)
	}

	data := response.Data

	var lastSeen time.Time
	if ts, ok := data["last-seen"].(float64); ok && ts > 0 {
		lastSeen = time.Unix(int64(ts), 0).UTC()
	}

	isDangerous := boolVal(data["is-listed"]) || boolVal(data["is-bot"]) || boolVal(data["is-exploit-bot"]) ||
		boolVal(data["is-proxy"]) || boolVal(data["is-spam-bot"]) || boolVal(data["is-spider"]) ||
		boolVal(data["is-spyware"]) || boolVal(data["is-malware"]) ||
		boolVal(data["is-dshield"]) || boolVal(data["is-hijacked"])

	return &domain.ThreatIntelRecord{
		IsTor:                boolVal(data["is-tor"]),
		NeutrinoIsListed:     boolVal(data["is-listed"]),
		NeutrinoIsBot:        boolVal(data["is-bot"]),
		NeutrinoIsExploitBot: boolVal(data["is-exploit-bot"]),
		NeutrinoIsProxy:      boolVal(data["is-proxy"]),
		NeutrinoIsSpamBot:    boolVal(data["is-spam-bot"]),
		NeutrinoIsSpider:     boolVal(data["is-spider"]),
		NeutrinoIsSpyware:    boolVal(data["is-spyware"]),
		NeutrinoIsMalware:    boolVal(data["is-malware"]),
		NeutrinoIsVPN:        boolVal(data["is-vpn"]),
		NeutrinoIsDShield:    boolVal(data["is-dshield"]),
		NeutrinoIsHijacked:   boolVal(data["is-hijacked"]),
		NeutrinoListCount:    intFromFloat(data["list-count"]),
		NeutrinoLastSeen:     lastSeen,
		NeutrinoCIDR:         stringFromData(data["cidr"]),
	}, isDangerous, nil
}

// ── helpers de extracción segura desde map[string]interface{} ──────────────

func boolVal(v interface{}) bool {
	b, _ := v.(bool)
	return b
}

func intFromFloat(v interface{}) int {
	f, _ := v.(float64)
	return int(f)
}

func stringFromData(v interface{}) string {
	s, _ := v.(string)
	return s
}

func stringVal(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func intVal(p *int) int {
	if p == nil {
		return 0
	}
	return *p
}
