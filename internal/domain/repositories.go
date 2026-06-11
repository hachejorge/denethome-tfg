package domain

import "time"

// ─────────────────────────────────────────────
// DeviceRepository
// Persistencia de dispositivos descubiertos en la red local.
// ─────────────────────────────────────────────

type DeviceRepository interface {
	// SaveOrUpdate inserta el dispositivo o actualiza sus campos si ya existe (clave: MAC).
	SaveOrUpdate(device Device) error

	// FindByMAC busca un dispositivo por su dirección MAC.
	// Devuelve (nil, nil) si no existe.
	FindByMAC(mac string) (*Device, error)

	FindAll() ([]Device, error)
	FindRecentNamesByIP(since time.Time) (map[string]string, error)

	UpdateNameAndType(mac string, name string, deviceType string) error
	SetKnown(mac string, isKnown bool) error

	DeleteDevice(mac string) error
	GetSummary() (*DeviceSummary, error)
}

// ─────────────────────────────────────────────
// ThreatIntelRepository
// Contrato de persistencia para proveedores de threat intelligence.
// Cada proveedor tiene su propia implementación apuntando a su propia tabla.
// ─────────────────────────────────────────────

type ThreatIntelRepository interface {
	// FindByIP busca el registro más reciente para la IP dada.
	// Devuelve (nil, nil) si no existe.
	FindByIP(ip string) (*ThreatIntelRecord, error)

	// SaveOrUpdate inserta o actualiza el registro para la IP dada.
	SaveOrUpdate(rec ThreatIntelRecord) error
}

type ThreatIntelQueryRepository interface {
	GetActiveIPs(sinceHours int) ([]string, error)
	FindAbuseByIP(ip string) (*ThreatIntelRecord, error)
	FindVirusTotalByIP(ip string) (*ThreatIntelRecord, error)
	FindNeutrinoByIP(ip string) (*ThreatIntelRecord, error)
	GetThreatsSummary(sinceHours int) (*ThreatsSummary, error)
}
type NotificationChannelRepository interface {
	GetEnabledChannels() ([]NotificationChannel, error)
	SetChannels([]NotificationChannel) error
	GetAllChannels() ([]NotificationChannel, error)
}

type AlertPreferencesRepository interface {
	IsEnabled(alertType string) (bool, error)
	SetEnabled([]string) error
	FindAll() ([]AlertPreference, error)
}

type TrafficMinuteRepository interface {
	// Upsert inserta o acumula bytes sobre el registro existente
	// con la misma clave (bucket_time, ip, direction).
	Upsert(record TrafficMinute) error

	// FindByIP devuelve todos los registros de una IP en el rango dado.
	FindByIP(ip string, since time.Time) ([]TrafficMinute, error)

	// FindAll devuelve todos los registros desde una fecha.
	FindAll(since time.Time) ([]TrafficMinute, error)

	// DeleteOlderThan elimina registros cuyo bucket_time sea anterior al umbral.
	DeleteOlderThan(threshold time.Time) error

	// PruneOlderThanHour es un helper que elimina registros con más de 1 hora.
	PruneOlderThanHour() error
}
