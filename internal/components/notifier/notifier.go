package notifier

import (
	"denethome/internal/domain"
	"denethome/internal/infraestructure/messages"
	"log"
)

type Notifier interface {
	Notify(alert domain.Alert, config map[string]string) error
}

func GetNotifier(t string) Notifier {
	switch t {
	case "email":
		return &messages.GmailNotifier{}
	case "telegram":
		return &messages.TelegramNotifier{}
	default:
		return nil
	}
}

type NotificationService struct {
	Repo      domain.NotificationChannelRepository
	AlertRepo domain.AlertPreferencesRepository
	AlertChan chan domain.Alert
}

func (s *NotificationService) Start() {
	for alert := range s.AlertChan {

		enabled, err := s.AlertRepo.IsEnabled(alert.Type)
		if err != nil {
			log.Printf("[NOTIFIER] error comprobando alerta %s: %v", alert.Type, err)
			continue
		}
		if !enabled {
			log.Printf("[NOTIFIER] alerta %q desactivada, ignorando", alert.Type)
			continue
		}

		log.Printf("[NOTIFIER] alerta %q activa, procesando...", alert.Type)

		channels, err := s.Repo.GetEnabledChannels()
		if err != nil {
			log.Printf("[NOTIFIER] error obteniendo canales: %v", err)
			continue
		}

		if len(channels) == 0 {
			log.Printf("[NOTIFIER] no hay canales activos para la alerta %q", alert.Type)
			continue
		}

		for _, ch := range channels {
			notifier := GetNotifier(ch.Type)
			if notifier == nil {
				log.Printf("[NOTIFIER] tipo de canal desconocido: %s", ch.Type)
				continue
			}

			config := map[string]string{
				ch.Key: ch.Value,
			}

			log.Printf("[NOTIFIER] enviando alerta %q por %s → %s=%s", alert.Type, ch.Type, ch.Key, ch.Value)

			go func(n Notifier, a domain.Alert, cfg map[string]string, chType string) {
				if err := n.Notify(a, cfg); err != nil {
					log.Printf("[NOTIFIER] error enviando por %s: %v", chType, err)
				} else {
					log.Printf("[NOTIFIER] alerta enviada correctamente por %s", chType)
				}
			}(notifier, alert, config, ch.Type)
		}
	}
}
