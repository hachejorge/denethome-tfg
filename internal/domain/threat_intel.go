package domain

import "time"

// ThreatIntelRecord es la entidad persistida por cada provider de threat intelligence.

// Los campos numéricos opcionales (Reputation, EnginesMalicious, etc.) se
// almacenan como int con valor cero cuando el provider no los informa.
// El módulo de estadísticas decide cómo interpretarlos.
type ThreatIntelRecord struct {
	IP string

	// Campos comunes a todos los providers
	Country     string
	IsTor       bool
	Domain      string
	FirstSeen   time.Time
	LastChecked time.Time

	// AbuseIPDB
	AbuseScore   int // 0-100
	TotalReports int

	// VirusTotal
	Reputation   int // -100 a 100
	Malicious    int // Nº de Engines que marcaron la IP como maliciosa
	Harmless     int // Nº de Engines que marcaron la IP como limpia
	Suspicious   int // Nº de Engines que marcaron la IP como sospechosa
	Undetected   int // Nº de Engines que no detectaron la IP
	LastAnalysis time.Time
	Network      string
	ASOwner      string
	ASN          int

	// Neutrino
	NeutrinoIsListed     bool      // La IP aparece en al menos una lista
	NeutrinoIsBot        bool      // Bot genérico (fuerza bruta, crawlers maliciosos…)
	NeutrinoIsExploitBot bool      // Bot de escaneo de vulnerabilidades / DDoS
	NeutrinoIsProxy      bool      // Proxy abierto detectado
	NeutrinoIsSpamBot    bool      // Bot de spam (foros, comentarios…)
	NeutrinoIsSpider     bool      // Spider / scraper no autorizado
	NeutrinoIsSpyware    bool      // Spyware conocido
	NeutrinoIsMalware    bool      // Malware conocido
	NeutrinoIsVPN        bool      // Nodo VPN comercial
	NeutrinoIsDShield    bool      // Listado en DShield
	NeutrinoIsHijacked   bool      // Rango de IPs secuestrado (BGP hijack)
	NeutrinoListCount    int       // Nº de listas en las que aparece
	NeutrinoLastSeen     time.Time // Última vez detectada como maliciosa
	NeutrinoBlocklists   []string  // Categorías activas: "tor", "bot", "proxy"…
	NeutrinoCIDR         string    // Bloque CIDR al que pertenece la IP
}
