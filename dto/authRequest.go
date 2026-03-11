package dto

type LoginRequest struct {
	Email    string `json:"email" example:"email@email.com"`
	Password string `json:"password" example:"****"`
}

type UpdateInfoRequest struct {
	FirstName string `json:"first_name" example:"John"`
	LastName  string `json:"last_name" example:"Doe"`
	Email     string `json:"email" example:"john@doe.com"`
}

type UpdatePasswordRequest struct {
	Password        string `json:"password" example:"1234"`
	PasswordConfirm string `json:"password_confirm" example:"1234"`
}

type ApiKeyRequest struct {
	Email string `json:"email" example:"email@email.com"`
	App   string `json:"app" example:"xenvio"`
}
