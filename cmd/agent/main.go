package main

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"denethome/internal/components/capture"
	"denethome/internal/components/devices"
	"denethome/internal/components/notifier"
	"denethome/internal/components/trafficaggregator"
	"denethome/internal/components/trafficanalyser"
	"denethome/internal/components/trafficanalyser/templatemethod"
	"denethome/internal/domain"
	"denethome/internal/infraestructure/persistence/sqlite"
	"denethome/internal/infraestructure/threatintel"

	"github.com/joho/godotenv"
)

func main() {
	// ── Configuración ─────────────────────────────────────────────────────────
	err := godotenv.Load()
	if err != nil {
		fmt.Println("Error cargando .env:", err)
	}

	scanInterval, err := strconv.Atoi(os.Getenv("ARP_SCAN_INTERVAL"))
	if err != nil {
		fmt.Println("Error parsing ARP_SCAN_INTERVAL:", err)
		return
	}

	localNet := os.Getenv("LOCAL_NET")
	if localNet == "" {
		fmt.Println("LOCAL_NET no definido en .env")
		return
	}

	abuseip_key := os.Getenv("ABUSEIPDB_API_KEY")
	if abuseip_key == "" {
		fmt.Println("ABUSEIPDB_API_KEY no definido en .env")
		return
	}

	virustotal_key := os.Getenv("VIRUSTOTAL_API_KEY")
	if virustotal_key == "" {
		fmt.Println("VIRUSTOTAL_API_KEY no definido en .env")
		return
	}

	neutrino_user := os.Getenv("NEUTRINO_API_USER")
	if neutrino_user == "" {
		fmt.Println("NEUTRINO_API_USER no definido en .env")
		return
	}

	neutrino_key := os.Getenv("NEUTRINO_API_KEY")
	if neutrino_key == "" {
		fmt.Println("NEUTRINO_API_KEY no definido en .env")
		return
	}

	memTTL, _ := strconv.Atoi(os.Getenv("CACHE_TTL_IP_ABUSE"))
	dbRenew, _ := strconv.Atoi(os.Getenv("DB_RENEW_TTL_IP_ABUSE"))

	memTTLDur := time.Duration(memTTL) * time.Minute
	dbRenewDur := time.Duration(dbRenew) * time.Hour

	// ── Repositorios ──────────────────────────────────────────────────────────
	sqliteDB := sqlite.OpenSQLite(os.Getenv("DATABASE_PATH"))
	deviceRepo := sqlite.NewDevicesRepository(sqliteDB)
	abuseIPDBRepo := sqlite.NewAbuseIPDBRepository(sqliteDB)
	virusTotalRepo := sqlite.NewVirusTotalRepository(sqliteDB)
	neutrinoRepo := sqlite.NewNeutrinoRepository(sqliteDB)
	notifChannelRepo := sqlite.NewNotificationChannelRepository(sqliteDB)
	alertPrefRepo := sqlite.NewAlertPreferencesRepository(sqliteDB)
	trafficMinuteRepo := sqlite.NewTrafficMinuteRepository(sqliteDB)

	// ── Canales ───────────────────────────────────────────────────────────────
	newDeviceChan := make(chan domain.Device, 100)
	alertChan := make(chan domain.Alert, 50)

	// ── Publisher ────────────────────────────────────────────────────────────
	packetPublisher := &capture.PacketPublisher{}
	chanToDevices := packetPublisher.Subscribe()
	chanToTrafficAnalizer := packetPublisher.Subscribe()
	chanToTrafficAggregator := packetPublisher.Subscribe()

	// ── Processors de Threat Intelligence ────────────────────────────────────
	threatProcessors := []templatemethod.IPThreatProcessor{
		threatintel.NewAbuseIPDBProcessor(
			localNet,
			abuseIPDBRepo,
			memTTLDur,
			dbRenewDur,
			abuseip_key,
		),
		threatintel.NewVirusTotalProcessor(
			localNet,
			virusTotalRepo,
			memTTLDur,
			dbRenewDur,
			virustotal_key,
		),
		threatintel.NewNeutrinoProcessor(
			localNet,
			neutrinoRepo,
			memTTLDur,
			dbRenewDur,
			neutrino_key,
			neutrino_user,
		),
	}

	// ── Componentes ───────────────────────────────────────────────────────────
	captureComponent := capture.New(os.Getenv("IFACE"), os.Getenv("CAPTURE_MODE"), *packetPublisher)
	devicesComponent := devices.New(deviceRepo, chanToDevices, time.Duration(scanInterval)*time.Second, os.Getenv("OUI_PATH"), localNet, alertChan)
	trafficAnalyserComponent := trafficanalyser.New(chanToTrafficAnalizer, threatProcessors, alertChan)
	trafficAggregator := trafficaggregator.New(localNet, trafficMinuteRepo, 5*time.Second, chanToTrafficAggregator, alertChan)

	notificationService := &notifier.NotificationService{
		Repo:      notifChannelRepo,
		AlertRepo: alertPrefRepo,
		AlertChan: alertChan,
	}

	startAll(
		captureComponent.Start,
		devicesComponent.Start,
		trafficAnalyserComponent.Start,
		trafficAggregator.Start,
		notificationService.Start,
	)

	// ── Consumidor principal ──────────────────────────────────────────────────
	for d := range newDeviceChan {
		fmt.Printf("[DEVICES] Device discovered: MAC=%s IP=%s Vendor=%s\n", d.MAC, d.IP, d.Vendor)
	}
}

// startAll lanza cada función en su propia goroutine.
func startAll(fns ...func()) {
	for _, fn := range fns {
		go fn()
	}
}
