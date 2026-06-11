package handlers

import (
	"encoding/json"
	"net/http"

	"denethome/internal/domain"
)

type SettingsHandler struct {
	alertsRepo       domain.AlertPreferencesRepository
	notificationRepo domain.NotificationChannelRepository
}

func NewSettingsHandler(alertsRepo domain.AlertPreferencesRepository, notificationRepo domain.NotificationChannelRepository) *SettingsHandler {
	return &SettingsHandler{
		alertsRepo:       alertsRepo,
		notificationRepo: notificationRepo,
	}
}

// GET /devices
func (h *SettingsHandler) GetSettings(w http.ResponseWriter, r *http.Request) {
	alertPreferences, err := h.alertsRepo.FindAll()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	notificationPreferences, err := h.notificationRepo.GetAllChannels()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"alertPreferences":        alertPreferences,
		"notificationPreferences": notificationPreferences,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

type UpdateSettingsRequest struct {
	AlertPreferences        []AlertPreferenceUpdate        `json:"alertPreferences"`
	NotificationPreferences []NotificationPreferenceUpdate `json:"notificationPreferences"`
}

type AlertPreferenceUpdate struct {
	AlertType string `json:"AlertType"`
	Enabled   bool   `json:"Enabled"`
}

type NotificationPreferenceUpdate struct {
	Type    string `json:"Type"`
	Enabled bool   `json:"Enabled"`
	Key     string `json:"Key"`
	Value   string `json:"Value"`
}

// PUT /settings
func (h *SettingsHandler) UpdateSettings(w http.ResponseWriter, r *http.Request) {
	var req UpdateSettingsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	// Construir lista de alert types habilitados
	var enabledAlerts []string
	for _, pref := range req.AlertPreferences {
		if pref.Enabled {
			enabledAlerts = append(enabledAlerts, pref.AlertType)
		}
	}

	if err := h.alertsRepo.SetEnabled(enabledAlerts); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Mapear a domain.NotificationChannel
	channels := make([]domain.NotificationChannel, len(req.NotificationPreferences))
	for i, np := range req.NotificationPreferences {
		channels[i] = domain.NotificationChannel{
			Type:    np.Type,
			Enabled: np.Enabled,
			Key:     np.Key,
			Value:   np.Value,
		}
	}

	if err := h.notificationRepo.SetChannels(channels); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
