package domain

import (
	"fmt"
	"net"
	"time"
)

// Packet contiene la metadata mínima extraída de cada paquete capturado.
// Es el dato que fluye por chan Packet desde el ServicioCaptura al GestorFlujos.
type Packet struct {
	SrcMAC net.HardwareAddr
	DstMAC net.HardwareAddr

	SrcIP net.IP
	DstIP net.IP

	SrcPort  uint16
	DstPort  uint16
	Protocol string

	Size      int       // bytes del payload
	Timestamp time.Time // momento de captura

	// RSSI: potencia de señal en dBm. Solo disponible en modo monitor.
	// 0 significa "no disponible". Valores típicos: -30 (muy cerca) a -90 (lejos).
	RSSI int8
}

func (p Packet) String() string {
	ipInfo := "cifrado/sin IP"
	if p.SrcIP != nil {
		ipInfo = fmt.Sprintf("%s:%d → %s:%d [%s]",
			p.SrcIP, p.SrcPort,
			p.DstIP, p.DstPort,
			p.Protocol,
		)
	}
	rssiInfo := ""
	if p.RSSI != 0 {
		rssiInfo = fmt.Sprintf(" rssi=%ddBm", p.RSSI)
	}
	return fmt.Sprintf("Packet{ %s | mac=%s→%s | %dB%s }",
		ipInfo,
		macStr(p.SrcMAC),
		macStr(p.DstMAC),
		p.Size,
		rssiInfo,
	)
}

func macStr(m net.HardwareAddr) string {
	if m == nil {
		return "?"
	}
	return m.String()
}

func (p Packet) GetInternalIPandMAC(localNet string) (string, string) {
	_, network, err := net.ParseCIDR(localNet)
	if err != nil {
		return "", ""
	}
	srcIP := net.ParseIP(p.SrcIP.String())
	dstIP := net.ParseIP(p.DstIP.String())

	srcLocal := srcIP != nil && network.Contains(srcIP)
	dstLocal := dstIP != nil && network.Contains(dstIP)

	switch {
	case srcLocal && !dstLocal:
		return p.SrcIP.String(), p.SrcMAC.String()

	case !srcLocal && dstLocal:
		return p.DstIP.String(), p.DstMAC.String()

	default:
		return "", ""
	}
}

func (p Packet) GetExternalIP(localNet string) (string, bool) {
	_, network, err := net.ParseCIDR(localNet)
	if err != nil {
		return "", false
	}

	srcIP := net.ParseIP(p.SrcIP.String())
	dstIP := net.ParseIP(p.DstIP.String())

	srcLocal := srcIP != nil && network.Contains(srcIP)
	dstLocal := dstIP != nil && network.Contains(dstIP)

	switch {
	case srcLocal && !dstLocal:
		return dstIP.String(), true

	case !srcLocal && dstLocal:
		return srcIP.String(), true

	default:
		return "", false
	}
}

func (p Packet) ResolveDirection(localNet string) (string, string) {
	_, network, _ := net.ParseCIDR(localNet)

	srcLocal := network.Contains(p.SrcIP)
	dstLocal := network.Contains(p.DstIP)

	switch {
	case srcLocal && !dstLocal:
		return "outbound", p.SrcIP.String()

	case !srcLocal && dstLocal:
		return "inbound", p.DstIP.String()

	default:
		return "", ""
	}
}
