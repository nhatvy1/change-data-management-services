package vo

type CreateOrderRequest struct {
	UserID      string `json:"user_id" binding:"required,uuid"`
	TotalAmount string `json:"total_amount" binding:"required,decimal"`
}

type OrderResponse struct {
	ID          string `json:"id"`
	UserID      string `json:"user_id"`
	TotalAmount string `json:"total_amount"`
	Status      string `json:"status"`
	CreatedAt   string `json:"created_at"`
}
