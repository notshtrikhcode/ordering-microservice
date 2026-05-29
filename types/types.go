package types

type OrderRequest struct {
	Restaurant string   `json:"restaurant"` // "rostics", "vit"
	Items      []string `json:"items"`
}

type OrderResponse struct {
	Success bool     `json:"success"`
	Failed  []string `json:"failed, omitempty"`
	Message string   `json:"message"`
	Added   []string `json:"added,omitempty"`
}
