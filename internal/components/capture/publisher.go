package capture

import (
	"denethome/internal/domain"
)

// PacketPublisher distribuye Packet a todos los componentes suscritos.
// Actúa como bus central entre el componente de captura de Packet
// y los consumidores (devices, traffic analyser).
type PacketPublisher struct {
	subscribers []chan domain.Packet
}

// Notify envía un Packet a todos los canales suscritos.
func (p *PacketPublisher) Notify(f domain.Packet) {
	for _, ch := range p.subscribers {
		ch <- f
	}
}

// Subscribe registra un nuevo suscriptor y devuelve su canal de recepción.
func (p *PacketPublisher) Subscribe() chan domain.Packet {
	ch := make(chan domain.Packet, 100)
	p.subscribers = append(p.subscribers, ch)
	return ch
}
