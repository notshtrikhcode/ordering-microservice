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
	cfg config.AppConfig // Храним конфиг отдельно, чтобы не лезть в приватные поля сервиса
}

func NewOrderHandler(cfg config.AppConfig) *OrderHandler {
	return &OrderHandler{
		svc: service.New(cfg),
		cfg: cfg,
	}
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

	// Получаем конфиг ресторана через публичный метод сервиса
	restCfg, err := h.svc.GetConfig(req.Restaurant)
	if err != nil {
		resp.Success = false
		resp.Message = err.Error()
		writeJSON(w, http.StatusBadRequest, resp)
		return
	}

	// 1. Подключение к Redroid
	udid, err := h.svc.ConnectADB(restCfg.ADBPort)
	if err != nil {
		log.Printf("❌ Redroid connect error: %v", err)
		resp.Success = false
		resp.Message = fmt.Sprintf("VM is down: %v", err)
		writeJSON(w, http.StatusServiceUnavailable, resp)
		return
	}

	// 2. Старт Appium сессии
	driver, err := h.svc.StartSession(udid, restCfg.AppPackage, restCfg.AppActivity)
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
	var failed []string

	for _, item := range req.Items {
		// Передаём titleID из конфига ресторана
		if err := h.svc.FindAndClickItem(driver, item, restCfg.TitleID); err != nil {
			log.Printf("⚠️ Failed to add '%s': %v", item, err)
			failed = append(failed, item)
		} else {
			added = append(added, item)
			log.Printf("✅ Added '%s' to cart", item)
		}
	}

	resp.Added = added
	resp.Failed = failed

	if len(failed) > 0 {
		resp.Success = false
		resp.Message = fmt.Sprintf("partially processed: %d failed", len(failed))
	} else {
		resp.Message = "order processed"
	}

	writeJSON(w, http.StatusOK, resp)
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
