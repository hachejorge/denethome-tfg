package ws

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"time"

	"denethome/internal/domain"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	// Permitir cualquier origen — ajusta según tu política de CORS
	CheckOrigin: func(r *http.Request) bool { return true },
}

// ── DTOs (coinciden con los modelos del front) ────────────────────────────────

type TrafficGroup struct {
	ID    string `json:"id"`
	Bytes uint64 `json:"bytes"`
}

type TrafficSnapshot struct {
	Timestamp string         `json:"timestamp"`
	Groups    []TrafficGroup `json:"groups"`
}

type TrafficHistory struct {
	Inbound  []TrafficSnapshot `json:"inbound"`
	Outbound []TrafficSnapshot `json:"outbound"`
}

// ── Handler ───────────────────────────────────────────────────────────────────

type TrafficWsHandler struct {
	repo        domain.TrafficMinuteRepository
	devicesRepo domain.DeviceRepository
}

func NewTrafficWsHandler(repo domain.TrafficMinuteRepository, devicesRepo domain.DeviceRepository) *TrafficWsHandler {
	return &TrafficWsHandler{repo: repo, devicesRepo: devicesRepo}
}

// ServeHTTP — GET /ws/traffic → upgrade WebSocket, push TrafficHistory cada 5s.
func (h *TrafficWsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		fmt.Printf("[WS] upgrade error: %v\n", err)
		return
	}
	defer conn.Close()

	fmt.Println("[WS/traffic] client connected")

	// Push inmediato al conectar para que el front no espere 5s
	if err := h.pushHistory(conn); err != nil {
		fmt.Printf("[WS/traffic] first push error: %v\n", err)
		return
	}

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	// Goroutine para detectar desconexión del cliente
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
		}
	}()

	for {
		select {
		case <-done:
			fmt.Println("[WS/traffic] client disconnected")
			return
		case <-ticker.C:
			if err := h.pushHistory(conn); err != nil {
				fmt.Printf("[WS/traffic] write error: %v\n", err)
				return
			}
		}
	}
}

func (h *TrafficWsHandler) pushHistory(conn *websocket.Conn) error {
	history, err := h.buildHistory()
	if err != nil {
		return err
	}
	payload, err := json.Marshal(history)
	if err != nil {
		return err
	}
	return conn.WriteMessage(websocket.TextMessage, payload)
}

// ── Lógica de agregación ──────────────────────────────────────────────────────

const (
	numBuckets = 6
	topN       = 4
	othersKey  = "OTHERS"
	timeFmt    = "15:04"
)

func (h *TrafficWsHandler) buildHistory() (*TrafficHistory, error) {
	since := time.Now().UTC().
		Add(-time.Duration(numBuckets) * time.Minute).
		Truncate(time.Minute)

	records, err := h.repo.FindAll(since)
	if err != nil {
		return nil, fmt.Errorf("error leyendo traffic_minute: %w", err)
	}

	// Dispositivos vistos en los últimos 60 minutos
	devicesSince := time.Now().UTC().Add(-60 * time.Minute)
	nameByIP, err := h.devicesRepo.FindRecentNamesByIP(devicesSince)
	if err != nil {
		// No es crítico, seguimos sin nombres
		nameByIP = make(map[string]string)
	}

	return &TrafficHistory{
		Inbound:  buildSnapshots(records, "inbound", nameByIP),
		Outbound: buildSnapshots(records, "outbound", nameByIP),
	}, nil
}

// buildSnapshots genera exactamente `numBuckets` snapshots ordenados
// cronológicamente, rellenando minutos sin datos con grupos vacíos.
func buildSnapshots(records []domain.TrafficMinute, direction string, nameByIP map[string]string) []TrafficSnapshot {
	byBucket := make(map[time.Time]map[string]uint64)

	for _, r := range records {
		if r.Direction != direction {
			continue
		}
		bucket := r.TimeBucket.UTC().Truncate(time.Minute)
		if byBucket[bucket] == nil {
			byBucket[bucket] = make(map[string]uint64)
		}
		// Usa el nombre si existe, si no la IP
		id := r.IP
		if name, ok := nameByIP[r.IP]; ok {
			id = name
		}
		byBucket[bucket][id] += r.Bytes
	}

	now := time.Now().UTC().Truncate(time.Minute)
	snapshots := make([]TrafficSnapshot, 0, numBuckets)
	for i := numBuckets - 1; i >= 0; i-- {
		bucket := now.Add(-time.Duration(i) * time.Minute)
		snapshots = append(snapshots, buildSnapshot(bucket, byBucket[bucket]))
	}
	return snapshots
}

// buildSnapshot convierte ip→bytes en un TrafficSnapshot con top-4 + OTHERS.
func buildSnapshot(bucket time.Time, ipMap map[string]uint64) TrafficSnapshot {
	type entry struct {
		ip    string
		bytes uint64
	}

	flat := make([]entry, 0, len(ipMap))
	for ip, b := range ipMap {
		flat = append(flat, entry{ip, b})
	}

	sort.Slice(flat, func(i, j int) bool {
		return flat[i].bytes > flat[j].bytes
	})

	groups := make([]TrafficGroup, 0, topN+1)
	var othersTotal uint64

	for i, e := range flat {
		if i < topN {
			groups = append(groups, TrafficGroup{ID: e.ip, Bytes: e.bytes})
		} else {
			othersTotal += e.bytes
		}
	}

	// Incluir OTHERS siempre que haya IPs fuera del top
	if len(flat) > topN {
		groups = append(groups, TrafficGroup{ID: othersKey, Bytes: othersTotal})
	}

	return TrafficSnapshot{
		Timestamp: bucket.Format(timeFmt),
		Groups:    groups,
	}
}
