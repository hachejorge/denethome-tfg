package trafficanalyser

import (
	"denethome/internal/components/trafficanalyser/templatemethod"
	"denethome/internal/domain"
	"log"
)

type TrafficAnalyser struct {
	packetChan       <-chan domain.Packet
	threatProcessors []templatemethod.IPThreatProcessor
	alertChan        chan<- domain.Alert
}

func New(
	_packetChan <-chan domain.Packet,
	_threatProcessors []templatemethod.IPThreatProcessor,
	_alertChan chan<- domain.Alert,
) *TrafficAnalyser {

	return &TrafficAnalyser{
		packetChan:       _packetChan,
		threatProcessors: _threatProcessors,
		alertChan:        _alertChan,
	}
}

func (a *TrafficAnalyser) Start() {
	for flow := range a.packetChan {
		a.processFlow(flow)
	}
}

func (a *TrafficAnalyser) processFlow(packet domain.Packet) {

	// THREAT INTELLIGENCE — se lanza cada processor en su propia goroutine
	for _, p := range a.threatProcessors {
		log.Printf("[THREAT_ANALYSER] paquete recibido a procesar " + packet.String())

		p := p // captura de variable para la goroutine
		go p.ProcessIPThreat(packet, a.alertChan)
	}

}
