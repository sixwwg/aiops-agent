package dto

type ChatReqData struct {
	Model   string `json:"model"`
	Message string `json:"message"`
	UserID  string `json:"user_id"`
	ChatID  string `json:"chat_id"`
}
