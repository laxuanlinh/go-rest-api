package account

import (
	"encoding/json"
	"net/http"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (handler *Handler) GetAccounts(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type", "Application/JSON")
	json.NewEncoder(w).Encode(handler.service.GetAccounts())
}