// internal/components/trafficaggregator/traffic_aggregator.go
package trafficaggregator

import (
	"fmt"
	"sync"
	"time"

	"denethome/internal/domain"
)

// TrafficKey identifica de forma única un bucket de tráfico.
type TrafficKey struct {
	BucketTime time.Time
	IP         string
	Direction  string
}

// TrafficAggregator acumula paquetes en memoria y los vuelca
// periódicamente a la base de datos.
type TrafficAggregator struct {
	mu        sync.Mutex
	data      map[TrafficKey]uint64
	localNet  string
	repo      domain.TrafficMinuteRepository
	interval  time.Duration
	packets   <-chan domain.Packet
	alertChan chan<- domain.Alert
}

// New crea un TrafficAggregator listo para usar.
//
//	localNet  — CIDR de la red local (ej. "192.168.1.0/24")
//	repo      — repositorio donde se persisten los minutos
//	interval  — frecuencia de flush (ej. 5 * time.Second)
//	packetChan — canal compartido de paquetes (suscripción al PacketPublisher)
func New(
	localNet string,
	repo domain.TrafficMinuteRepository,
	interval time.Duration,
	packetChan <-chan domain.Packet,
	alertChan chan<- domain.Alert,
) *TrafficAggregator {
	return &TrafficAggregator{
		data:      make(map[TrafficKey]uint64),
		localNet:  localNet,
		repo:      repo,
		interval:  interval,
		packets:   packetChan,
		alertChan: alertChan,
	}
}

// Start lanza el componente: consume el canal de paquetes en una goroutine
// y arranca el ticker de flush. Cumple la firma func() del startAll del main.
func (a *TrafficAggregator) Start() {
	go a.consumePackets()
	a.startFlushLoop()
}

// consumePackets lee del canal y acumula bytes en el mapa interno.
func (a *TrafficAggregator) consumePackets() {
	for p := range a.packets {
		a.addPacket(p)
	}
}

// addPacket clasifica el paquete y acumula sus bytes.
func (a *TrafficAggregator) addPacket(p domain.Packet) {
	now := time.Now().Truncate(time.Minute)

	dir, ip := p.ResolveDirection(a.localNet)
	if dir == "" {
		return
	}

	key := TrafficKey{
		BucketTime: now,
		IP:         ip,
		Direction:  dir,
	}

	a.mu.Lock()
	a.data[key] += uint64(p.Size)
	a.mu.Unlock()

	if a.data[key] > 1000000 { // umbral de 1MB por minuto para alertar
		alert := domain.Alert{
			Type:    "too_much_traffic",
			Message: fmt.Sprintf("Tráfico elevado detectado: %d bytes en %s dirección %s para IP %s", a.data[key], dir, dir, ip),
		}
		a.alertChan <- alert
	}
}

// startFlushLoop vuelca el mapa a la BD cada `interval`.
func (a *TrafficAggregator) startFlushLoop() {
	ticker := time.NewTicker(a.interval)
	defer ticker.Stop()

	for range ticker.C {
		a.flush()
	}
}

// flush extrae el mapa actual de forma atómica y persiste cada entrada.
func (a *TrafficAggregator) flush() {
	a.mu.Lock()
	snapshot := a.data
	a.data = make(map[TrafficKey]uint64)
	a.mu.Unlock()

	if len(snapshot) == 0 {
		return
	}

	for key, bytes := range snapshot {
		record := domain.TrafficMinute{
			TimeBucket: key.BucketTime,
			IP:         key.IP,
			Direction:  key.Direction,
			Bytes:      bytes,
		}
		if err := a.repo.Upsert(record); err != nil {
			fmt.Printf("[TRAFFIC-AGG] error persistiendo %+v: %v\n", key, err)
		}
	}

	// Limpieza automática de datos con más de 1 hora
	if err := a.repo.PruneOlderThanHour(); err != nil {
		fmt.Printf("[TRAFFIC-AGG] error en prune: %v\n", err)
	}
}
