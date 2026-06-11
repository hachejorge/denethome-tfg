package devices

import (
	"denethome/internal/domain"
	"denethome/internal/infraestructure/net"
	"fmt"
	gnet "net"
	"time"
)

type DeviceManager struct {
	repo       domain.DeviceRepository
	packetChan <-chan domain.Packet
	interval   time.Duration
	ouiPath    string
	localNet   string
	ipMacCache map[string]string // cache IP → MAC para evitar resolver cada vez
	alertChan  chan<- domain.Alert

	lastDBWrite     map[string]time.Time // MAC → última escritura en DB
	dbWriteInterval time.Duration        // p.ej. 30s

}

func New(_repository domain.DeviceRepository, _packetChan <-chan domain.Packet, _interval time.Duration, _ouiPath string, _localNet string, _alertChan chan<- domain.Alert) *DeviceManager {
	return &DeviceManager{
		repo:        _repository,
		packetChan:  _packetChan,
		interval:    _interval,
		ouiPath:     _ouiPath,
		localNet:    _localNet,
		ipMacCache:  make(map[string]string),
		alertChan:   _alertChan,
		lastDBWrite: make(map[string]time.Time),
	}
}

func (m *DeviceManager) resolveMAC(ip, mac string) string {
	// 1. Si ya viene en el flow → guardamos y usamos
	if mac != "" {
		m.ipMacCache[ip] = mac
		return mac
	}

	// 2. Cache
	if cached, ok := m.ipMacCache[ip]; ok {
		return cached
	}

	// 3. ARP activo
	resolved, err := net.ArpingResolveMAC(ip)
	if err == nil && resolved != "" {
		m.ipMacCache[ip] = resolved
		return resolved
	}

	return ""
}

func (m *DeviceManager) ProcessDevice(d domain.Device) {

	d.MAC = NormalizeMAC(d.MAC)
	if d.MAC == "" {
		return
	}

	if !domain.IsInsideLocalNetwork(d.IP, m.localNet) {
		return
	}

	existing, err := m.repo.FindByMAC(d.MAC)
	if err != nil {
		// Error DB → no se puede determinar si es nuevo o no, se ignora
		return
	}

	now := time.Now()
	d.LastSeen = now

	mac, err := gnet.ParseMAC(d.MAC)
	if err != nil {
		// MAC inválida → no global, no vendor
		d.IsUniversallyAdministeredMac = false
		d.Vendor = ""
	} else {
		d.IsUniversallyAdministeredMac, d.Vendor = isGlobalAndVendor(mac, m.ouiPath)
	}

	if existing == nil {
		d.FirstSeen = now
		m.repo.SaveOrUpdate(d)

		fmt.Printf("[DEVICES] Nuevo dispositivo detectado: IP %s, MAC %s, Vendor %s\n", d.IP, d.MAC, d.Vendor)

		a := domain.Alert{
			Type: "new_device",
			Message: fmt.Sprintf(
				"Nuevo dispositivo detectado\nMAC: %s\nIP: %s\nVendor: %s\nMAC pública: %v\nPrimera vez visto: %s",
				d.MAC,
				d.IP,
				func() string {
					if d.Vendor == "" {
						return "desconocido"
					}
					return d.Vendor
				}(),
				d.IsUniversallyAdministeredMac,
				d.FirstSeen.Format("02/01/2006 15:04:05"),
			),
		}
		m.alertChan <- a
	} else {
		d.FirstSeen = existing.FirstSeen
		m.ipMacCache[d.IP] = d.MAC
	}

}

func (m *DeviceManager) flushToDB() {
	now := time.Now()
	for _, mac := range m.ipMacCache {
		last, ok := m.lastDBWrite[mac]
		if ok && now.Sub(last) < m.interval {
			continue // aún no toca
		}
		existing, err := m.repo.FindByMAC(mac)
		if err != nil || existing == nil {
			continue
		}
		existing.LastSeen = now
		m.repo.SaveOrUpdate(*existing)
		m.lastDBWrite[mac] = now
	}
}

// - Escanea ARP periódicamente
// - Procesa dispositivos
// - Alerta cuando detecta uno nuevo
func (m *DeviceManager) Start() {

	ticker := time.NewTicker(m.interval)
	defer ticker.Stop()

	for {
		select {

		// Recibir paquetes capturados
		case packet := <-m.packetChan:
			ip, mac := packet.GetInternalIPandMAC(m.localNet)
			if ip != "" {
				mac = m.resolveMAC(ip, mac)

				if mac != "" {
					device := domain.Device{
						IP:  ip,
						MAC: mac,
					}
					m.ProcessDevice(device)
				}
			}

		// ARP
		case <-ticker.C:
			m.flushToDB()
			devs, err := net.ScanARP()
			if err != nil {
				continue
			}

			for _, d := range devs {
				if m.ipMacCache[d.IP] != d.MAC {
					m.ipMacCache[d.IP] = d.MAC
					m.ProcessDevice(d)
				}
			}
		}
	}
}
