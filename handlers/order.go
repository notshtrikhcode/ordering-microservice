package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	config "github.com/notshtrikhcode/ordering-microservice/configs"
	"github.com/notshtrikhcode/ordering-microservice/service"
	"github.com/notshtrikhcode/ordering-microservice/types"
)

type OrderHandler struct {
	svc *service.AppiumService
}

func NewOrderHandler(cfg config.AppConfig) *OrderHandler {
	return &OrderHandler{svc: service.New(cfg)}
}

func (h *OrderHandler) HandleOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, `{"error":"method_not_allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	var req types.OrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid_json"}`, http.StatusBadRequest)
		return
	}

	log.Printf("📥 Gateway → Order: Restaurant=%s | Items=%v", req.Restaurant, req.Items)

	resp := types.OrderResponse{Success: true}
	var devCfg config.DeviceConfig

	switch req.Restaurant {
	case "rostics":
		devCfg = h.svc.cfg.Rostics //depricated
	case "vit":
		devCfg = h.svc.cfg.Vit
	default:
		resp.Success = false
		resp.Message = "unsupported restaurant"
		writeJSON(w, http.StatusBadRequest, resp)
		return
	}

	// 1. Подключение к Redroid
	udid, err := h.svc.ConnectADB(devCfg.ADBPort)
	if err != nil {
		log.Printf("❌ Redroid connect error: %v", err)
		resp.Success = false
		resp.Message = fmt.Sprintf("VM is down: %v", err)
		writeJSON(w, http.StatusServiceUnavailable, resp)
		return
	}

	// 2. Старт Appium сессии
	driver, err := h.svc.StartSession(udid, devCfg.AppPackage, devCfg.AppActivity)
	if err != nil {
		log.Printf("❌ Appium session error: %v", err)
		resp.Success = false
		resp.Message = fmt.Sprintf("Appium failed: %v", err)
		writeJSON(w, http.StatusServiceUnavailable, resp)
		return
	}
	defer h.svc.CloseSession(driver)

	// 3. Обработка позиций
	added := []string{}
	for _, item := range req.Items {
		if err := h.svc.FindAndClickItem(driver, item); err != nil {
			log.Printf("⚠️ Failed to add '%s': %v", item, err)
			resp.Success = false
			resp.Message = fmt.Sprintf("failed to find '%s'", item)
			// Можно продолжить или прервать. Здесь продолжаем.
		} else {
			added = append(added, item)
			log.Printf("✅ Added '%s' to cart", item)
		}
	}

	resp.Added = added
	resp.Message = "order processed"
	writeJSON(w, http.StatusOK, resp)
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
