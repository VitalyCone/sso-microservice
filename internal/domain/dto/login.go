package dto

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	AppID     int    `json:"app_id"`
}