package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"denethome/internal/domain"
)

type DevicesHandler struct {
	repo domain.DeviceRepository
}

func NewDevicesHandler(repo domain.DeviceRepository) *DevicesHandler {
	return &DevicesHandler{repo: repo}
}

// GET /devices
func (h *DevicesHandler) GetDevices(w http.ResponseWriter, r *http.Request) {
	devices, err := h.repo.FindAll()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(devices)
}

type UpdateDeviceRequest struct {
	Name  *string `json:"Name"`
	Type  *string `json:"Type"`
	Known *bool   `json:"Known"`
}

// PUT /devices/{mac}
func (h *DevicesHandler) UpdateDevice(w http.ResponseWriter, r *http.Request) {
	mac, err := url.PathUnescape(r.PathValue("mac"))
	if err != nil || mac == "" {
		http.Error(w, "mac is required", http.StatusBadRequest)
		return
	}

	var body UpdateDeviceRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}

	if body.Known != nil {
		if err := h.repo.SetKnown(mac, *body.Known); err != nil {
			fmt.Printf("[PUT /devices/%s] error actualizando known: %v", mac, err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}

	if body.Name != nil || body.Type != nil {
		name := ""
		typ := ""
		if body.Name != nil {
			name = *body.Name
		}
		if body.Type != nil {
			typ = *body.Type
		}

		if err := h.repo.UpdateNameAndType(mac, name, typ); err != nil {
			fmt.Printf("[PUT /devices/%s] error en repo: %v", mac, err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}

	w.WriteHeader(http.StatusNoContent)
}

// handler
func (h *DevicesHandler) DeleteDevice(w http.ResponseWriter, r *http.Request) {
	mac, err := url.PathUnescape(r.PathValue("mac"))
	if err != nil || mac == "" {
		http.Error(w, "mac is required", http.StatusBadRequest)
		return
	}

	if err := h.repo.DeleteDevice(mac); err != nil {
		fmt.Printf("[DELETE /devices/%s] error en repo: %v", mac, err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	fmt.Printf("[DELETE /devices/%s] eliminado correctamente", mac)
	w.WriteHeader(http.StatusNoContent)
}

func (h *DevicesHandler) GetDevicesSummary(w http.ResponseWriter, r *http.Request) {
	summary, err := h.repo.GetSummary()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(summary)
}
