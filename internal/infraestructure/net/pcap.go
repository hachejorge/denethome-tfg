package net

import (
	"time"

	"denethome/internal/domain"

	"github.com/google/gopacket"
	"github.com/google/gopacket/layers"
	"github.com/google/gopacket/pcap"
)

func OpenHandle(iface string) (*pcap.Handle, error) {
	return pcap.OpenLive(iface, 65535, true, pcap.BlockForever)
}

func OpenPacketSource(handle *pcap.Handle) <-chan gopacket.Packet {
	ps := gopacket.NewPacketSource(handle, handle.LinkType())
	ps.DecodeOptions.Lazy = true
	ps.DecodeOptions.NoCopy = true
	return ps.Packets()
}

// ── Modo managed ──────────────────────────────────────────────────────────────
// Captura tráfico IP del propio equipo. La interfaz actúa como Ethernet
// sobre WiFi (tramas 802.3). No requiere modo monitor.

func ProcessManagedPacket(packet gopacket.Packet) (domain.Packet, bool) {
	ethLayer := packet.Layer(layers.LayerTypeEthernet)
	ipLayer := packet.Layer(layers.LayerTypeIPv4)
	if ethLayer == nil || ipLayer == nil {
		return domain.Packet{}, false
	}

	eth := ethLayer.(*layers.Ethernet)
	ip := ipLayer.(*layers.IPv4)

	var srcPort, dstPort uint16
	var protocol string

	if tcpLayer := packet.Layer(layers.LayerTypeTCP); tcpLayer != nil {
		tcp := tcpLayer.(*layers.TCP)
		srcPort = uint16(tcp.SrcPort)
		dstPort = uint16(tcp.DstPort)
		protocol = "TCP"
	} else if udpLayer := packet.Layer(layers.LayerTypeUDP); udpLayer != nil {
		udp := udpLayer.(*layers.UDP)
		srcPort = uint16(udp.SrcPort)
		dstPort = uint16(udp.DstPort)
		protocol = "UDP"
	} else {
		return domain.Packet{}, false

	}

	p := domain.Packet{
		SrcMAC:    eth.SrcMAC,
		DstMAC:    eth.DstMAC,
		SrcIP:     ip.SrcIP,
		DstIP:     ip.DstIP,
		SrcPort:   srcPort,
		DstPort:   dstPort,
		Protocol:  protocol,
		Size:      len(packet.Data()),
		Timestamp: time.Now(),
	}
	return p, true
}

// ── Modo monitor (802.11) ─────────────────────────────────────────────────────
// Captura tramas WiFi crudas del aire. La interfaz debe estar en modo monitor
// antes de llamar a Start (ver README, comando `iw`).
//
// Stack típico:
//   RadioTap → Dot11 → LLC → SNAP → IPv4/IPv6 → TCP/UDP
//
// RadioTap es una cabecera añadida por el driver con metadatos de la trama
// (canal, RSSI, velocidad...). No forma parte del estándar 802.11 pero todos
// los drivers Linux la incluyen en modo monitor.
//
// Qué podemos extraer SIN descifrar WPA2:
//   - MACs de todos los dispositivos (src, dst, BSSID)
//   - Tipo de trama (beacon, probe, data...)
//   - RSSI (potencia de señal)
//   - IPs solo si la red es abierta (payload cifrado en WPA2/WPA3)

func ProcessMonitorPacket(packet gopacket.Packet) (domain.Packet, bool) {
	radioTap := extractRadioTap(packet)

	dot11Layer := packet.Layer(layers.LayerTypeDot11)
	if dot11Layer == nil {
		return domain.Packet{}, false
	}
	dot11 := dot11Layer.(*layers.Dot11)

	// Solo tramas de datos. Beacons y probes no tienen payload IP.
	if dot11.Type.MainType() != layers.Dot11TypeData {
		return domain.Packet{}, false
	}

	p := domain.Packet{
		SrcMAC:    dot11.Address2,
		DstMAC:    dot11.Address1,
		Size:      len(packet.Data()),
		Timestamp: time.Now(),
		RSSI:      radioTap.rssi,
	}

	// IPs disponibles solo en redes abiertas o tráfico descifrado.
	if ip4 := packet.Layer(layers.LayerTypeIPv4); ip4 != nil {
		ip := ip4.(*layers.IPv4)
		p.SrcIP = ip.SrcIP
		p.DstIP = ip.DstIP

		if tcp := packet.Layer(layers.LayerTypeTCP); tcp != nil {
			t := tcp.(*layers.TCP)
			p.SrcPort = uint16(t.SrcPort)
			p.DstPort = uint16(t.DstPort)
			p.Protocol = "TCP"
		} else if udp := packet.Layer(layers.LayerTypeUDP); udp != nil {
			u := udp.(*layers.UDP)
			p.SrcPort = uint16(u.SrcPort)
			p.DstPort = uint16(u.DstPort)
			p.Protocol = "UDP"
		}
	}

	return p, true
}

// ── RadioTap helper ───────────────────────────────────────────────────────────

type radioMeta struct {
	rssi int8 // dBm, negativo. Ejemplo: -65 dBm
}

func extractRadioTap(packet gopacket.Packet) radioMeta {
	rtLayer := packet.Layer(layers.LayerTypeRadioTap)
	if rtLayer == nil {
		return radioMeta{}
	}
	rt := rtLayer.(*layers.RadioTap)
	return radioMeta{rssi: int8(rt.DBMAntennaSignal)}
}
