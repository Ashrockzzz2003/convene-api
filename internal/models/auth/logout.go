package authmodels

type LogoutRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (r *LogoutRequest) Validate() error {
	return nil
}

type LogoutResponse struct {
}
