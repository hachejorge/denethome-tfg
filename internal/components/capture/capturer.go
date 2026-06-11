package capture

import (
	"fmt"
	"log"

	"denethome/internal/infraestructure/net"
)

// CaptureMode define cómo capturar tráfico.
type CaptureMode int

type Capturer struct {
	iface       string
	captureType string // "managed" o "monitor"
	publisher   PacketPublisher
}

// ModeManaged: modo normal. Captura tráfico IP de tu propio equipo.
// La interfaz actúa como Ethernet sobre WiFi (tramas 802.3).

// ModeMonitor: modo monitor 802.11. Captura tramas WiFi crudas del aire.
// La interfaz debe estar ya en modo monitor antes de llamar a StartCapture.
// Ver README para cómo activarlo con `iw`.

func New(_iface string, _captureType string, _packetPublisher PacketPublisher) *Capturer {
	return &Capturer{
		iface:       _iface,
		captureType: _captureType,
		publisher:   _packetPublisher,
	}
}

func (c *Capturer) Start() {
	handle, err := net.OpenHandle(c.iface)
	if err != nil {
		log.Fatalf("[CAPTURER] no se pudo abrir interfaz %q: %v", c.iface, err)
	}
	defer handle.Close()

	fmt.Printf("[CAPTURER] interfaz=%s modo=%s linktype=%s\n",
		c.iface, c.captureType, handle.LinkType())

	for pkt := range net.OpenPacketSource(handle) {
		switch c.captureType {
		case "monitor":
			p, success := net.ProcessMonitorPacket(pkt)
			if success {
				c.publisher.Notify(p)
				//fmt.Printf("[CAPTURER] procesado paquete monitor \n")

			}

		case "managed":
			p, success := net.ProcessManagedPacket(pkt)
			if success {
				c.publisher.Notify(p)
				//fmt.Printf("[CAPTURER] procesado paquete managed \n")

			}

		default:
			log.Fatalf("capture: tipo de captura desconocido: %q", c.captureType)
		}
	}
}
