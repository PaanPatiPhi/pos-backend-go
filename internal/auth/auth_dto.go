package auth

type UserRole string

const (
	UserRoleStaff UserRole = "staff"
	UserRoleOwner UserRole = "owner"
)

type SignUpRequest struct {
	UserName string   `json:"user_name" binding:"required"`
	Email    string   `json:"email" binding:"required"`
	Password string   `json:"password" binding:"required"`
	Role     UserRole `json:"role" binding:"required"`
}

type LogInRequest struct {
	UserName string `json:"user_name" binding:"required"`
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type AuthResponse struct {
	AccessToken string      `json:"accessToken"`
	User        UserResponse `json:"user"`
}

type UserResponse struct {
	ID    string   `json:"id"`
	Name  string   `json:"name"`
	Email string   `json:"email"`
	Role  UserRole `json:"role"`
}