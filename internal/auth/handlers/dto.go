package handlers

type signUpRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
