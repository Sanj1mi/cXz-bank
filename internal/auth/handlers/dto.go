package handlers

type signUpRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type verifyEmailToken struct {
	Token string `json:"token"`
}
