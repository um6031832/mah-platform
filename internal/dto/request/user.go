package request

type RegistrationRequest struct {
	Address  string `json:"address" binding:"required"`
	FullName string `json:"full_name" binding:"required"`
	Password string `json:"password" binding:"required"`
	Username string `json:"username" binding:"required,min=3,max=50"`
	Class    int8   `json:"class"`
}

type RegisterRequest struct {
	Email    string `json:"email" binding:"required"`
	Username string `json:"username" binding:"required,min=3,max=50"`
	Password string `json:"password" binding:"required,min=8"`
	FullName string `json:"full_name"`
	Age      int8   `json:"age"`
	Class    int8   `json:"class"`
}

type VerifyEmailRequest struct {
	Email string `json:"email" binding:"required,email"`
	Code  string `json:"code" binding:"required,len=6"`
}

type Login struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" bind:"required"`
}
