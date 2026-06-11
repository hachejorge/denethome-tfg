package main

import (
	"fmt"
	"net/http"
	"os"

	"denethome/internal/api"
	"denethome/internal/api/handlers"
	"denethome/internal/api/ws"
	"denethome/internal/infraestructure/persistence/sqlite"

	"github.com/joho/godotenv"

	_ "github.com/mattn/go-sqlite3"
)

func main() {

	if err := godotenv.Load(); err != nil {
		fmt.Println("Aviso: no se cargó .env:", err)
	}
	dbPath := os.Getenv("DATABASE_PATH")

	if dbPath == "" {
		dbPath = "./var/denethome.db"
	}

	db := sqlite.OpenSQLite(dbPath)

	deviceRepo := sqlite.NewDevicesRepository(db)
	threatRepo := sqlite.NewThreatQueryRepository(db)
	trafficRepo := sqlite.NewTrafficMinuteRepository(db)
	alertsRepo := sqlite.NewAlertPreferencesRepository(db)
	notificationRepo := sqlite.NewNotificationChannelRepository(db)

	deviceHandler := handlers.NewDevicesHandler(deviceRepo)
	threatHandler := handlers.NewThreatHandler(threatRepo)
	trafficWsHandler := ws.NewTrafficWsHandler(trafficRepo, deviceRepo)
	settingsHandler := handlers.NewSettingsHandler(alertsRepo, notificationRepo)

	mux := http.NewServeMux()
	api.RegisterRoutes(mux, deviceHandler, threatHandler, trafficWsHandler, settingsHandler)

	api.StartServer(mux)
}
