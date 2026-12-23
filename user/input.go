package user

type RegisterUserInput struct {
	Name       string `json:"name" binding:"required,max=100"`
	Occupation string `json:"occupation" binding:"required,max=100"`
	Email      string `json:"email" binding:"required,email,max=254"`
	Password   string `json:"password" binding:"required,min=8,max=72"`
}
type LoginInput struct {
	Email    string `json:"email" binding:"required,email,max=254"`
	Password string `json:"password" binding:"required,max=72"`
}
type CheckEmailInput struct {
	Email string `json:"email" binding:"required,email,max=254"`
}
