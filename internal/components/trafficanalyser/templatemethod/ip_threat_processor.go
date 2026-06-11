package templatemethod

import (
	"fmt"
	"log"
	"sync"
	"time"

	"denethome/internal/domain"
)

// IPThreatProcessor define el contrato público del patrón Template Method.
// Los consumers del paquete sólo dependen de esta interfaz.
type IPThreatProcessor interface {
	ProcessIPThreat(p domain.Packet, alertChan chan<- domain.Alert) bool
}

// ----------------------------------------------------------------------------
// Cache de memoria (thread-safe, TTL por entrada)
// ----------------------------------------------------------------------------

type cacheEntry struct {
	record    *domain.ThreatIntelRecord
	expiresAt time.Time
}

type memoryCache struct {
	mu      sync.RWMutex
	entries map[string]cacheEntry
}

func newMemoryCache() *memoryCache {
	return &memoryCache{entries: make(map[string]cacheEntry)}
}

func (c *memoryCache) get(ip string) (*domain.ThreatIntelRecord, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	e, ok := c.entries[ip]
	if !ok || time.Now().After(e.expiresAt) {
		return nil, false
	}
	return e.record, true
}

func (c *memoryCache) set(ip string, rec *domain.ThreatIntelRecord, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[ip] = cacheEntry{record: rec, expiresAt: time.Now().Add(ttl)}
}

// ----------------------------------------------------------------------------
// BaseThreatProcessor — implementa el Template Method.
// Los providers concretos embeben este struct y sólo implementan QueryExternalAPI.
// ----------------------------------------------------------------------------

// BaseThreatProcessor contiene el algoritmo fijo (Template Method) y los
// helpers compartidos por todos los providers.
type BaseThreatProcessor struct {
	name        string
	localNet    string
	cache       *memoryCache
	memCacheTTL time.Duration
	dbRenewTTL  time.Duration
	repo        domain.ThreatIntelRepository
	apiKey      string

	inFlight   map[string]*sync.WaitGroup
	inFlightMu sync.Mutex

	// querier apunta al provider concreto que embebe este struct,
	// permitiendo el despacho al paso "abstracto" correcto.
	querier ExternalAPIQuerier
}

func (b *BaseThreatProcessor) acquireIP(ip string) (*sync.WaitGroup, bool) {
	b.inFlightMu.Lock()
	defer b.inFlightMu.Unlock()

	if wg, exists := b.inFlight[ip]; exists {
		return wg, false // ya hay alguien trabajando
	}

	wg := &sync.WaitGroup{}
	wg.Add(1)
	b.inFlight[ip] = wg
	return wg, true // este goroutine es el "owner"
}

func (b *BaseThreatProcessor) releaseIP(ip string) {
	b.inFlightMu.Lock()
	wg := b.inFlight[ip]
	b.inFlightMu.Unlock()

	wg.Done()

	b.inFlightMu.Lock()
	delete(b.inFlight, ip)
	b.inFlightMu.Unlock()
}

// ProcessIPThreat es el Template Method: define el algoritmo paso a paso.
// Devuelve true si la IP fue encontrada/consultada con éxito, false en caso
// de error en la API externa (único caso de retorno negativo).
func (b *BaseThreatProcessor) ProcessIPThreat(p domain.Packet, alertChan chan<- domain.Alert) bool {
	ip, hit := p.GetExternalIP(b.localNet)
	if !hit {
		return false
	}

	wg, isOwner := b.acquireIP(ip)

	if !isOwner {
		// Otro ya está resolviendo → esperamos
		wg.Wait()

		// Tras esperar, debería estar en cache o DB
		if b.hitMemoryCache(ip) {
			return true
		}
		rec, hit := b.fetchFromDB(ip)
		return hit && rec != nil
	}

	// Este goroutine es el responsable
	defer b.releaseIP(ip)

	// Paso 1: memoria cache
	if b.hitMemoryCache(ip) {
		log.Printf("[THREAT_ANALYSER : %s] IP %s encontrada en cache, ignorando", b.name, ip)

		return true
	}

	// Paso 2: base de datos
	rec, hit := b.fetchFromDB(ip)
	if hit {
		b.warmMemoryCache(ip, rec)
		return true
	}

	// Paso 3: API externa (operación abstracta — delegada al provider concreto)
	apiResult, sendAlert, err := b.querier.QueryExternalAPI(ip)
	if err != nil {
		log.Printf("[THREAT_ANALYSER : %s] Error consultando API para %s: %v", b.name, ip, err)
		return false
	}
	if sendAlert {
		log.Printf("[THREAT_ANALYSER : %s] ALERTA: IP %s considerada peligrosa\n", b.name, ip)
		internalIp, _ := p.GetInternalIPandMAC(b.localNet)

		a := domain.Alert{
			Type: "ip_threat",
			Message: fmt.Sprintf(
				"El analizador %s ha detectado un riesgo elevado en la IP %s\nEl dispositivo que se ha comunicado con esta dirección es el de IP %s\nÚltimo análisis: %s",
				b.name,
				ip,
				internalIp,
				time.Now().Format("02/01/2006 15:04"),
			),
		}
		alertChan <- a
	}
	// Paso 4: persistir y calentar cache
	b.persistResult(ip, apiResult, rec)
	return true
}

// hitMemoryCache comprueba si la IP está en la cache en memoria y aún no ha expirado.
func (b *BaseThreatProcessor) hitMemoryCache(ip string) bool {
	_, ok := b.cache.get(ip)
	return ok
}

// fetchFromDB consulta el repositorio. Renueva la entrada si ha expirado (dbRenewTTL).
// Devuelve (record, true) si existe y es válido; (nil, false) en caso contrario.
func (b *BaseThreatProcessor) fetchFromDB(ip string) (*domain.ThreatIntelRecord, bool) {
	rec, err := b.repo.FindByIP(ip)
	if err != nil || rec == nil {
		return nil, false
	}
	if time.Since(rec.LastChecked) > b.dbRenewTTL {
		// Registro demasiado antiguo: forzar re-consulta a la API
		return rec, false
	}
	return rec, true
}

// warmMemoryCache guarda el registro en la cache de memoria con el TTL configurado.
func (b *BaseThreatProcessor) warmMemoryCache(ip string, rec *domain.ThreatIntelRecord) {
	b.cache.set(ip, rec, b.memCacheTTL)
}

// persistResult guarda o actualiza el resultado en BD y calienta la cache.
// Si ya existía un registro previo (rec != nil), lo usa como base para la
// actualización; en caso contrario crea uno nuevo.
func (b *BaseThreatProcessor) persistResult(ip string, apiResult *domain.ThreatIntelRecord, existing *domain.ThreatIntelRecord) {
	if apiResult == nil {
		return
	}
	apiResult.IP = ip
	apiResult.LastChecked = time.Now()
	if existing != nil && existing.FirstSeen != (time.Time{}) {
		apiResult.FirstSeen = existing.FirstSeen
	} else {
		apiResult.FirstSeen = apiResult.LastChecked
	}

	if err := b.repo.SaveOrUpdate(*apiResult); err != nil {
		log.Printf("[THREAT_ANALYSER : %s] Error persistiendo resultado para %s: %v", b.name, ip, err)
		return
	}
	b.warmMemoryCache(ip, apiResult)
}

func (b *BaseThreatProcessor) APIKey() string { return b.apiKey }
