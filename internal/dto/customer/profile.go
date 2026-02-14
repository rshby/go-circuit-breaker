package customer

type GetProfileRequest struct {
	ID uint64 `json:"-" validate:"required"`
}

type GetProfileResponse struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}
