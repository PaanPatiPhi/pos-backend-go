package auth

import (
	"github.com/jmoiron/sqlx"
)

type AuthRepository struct {
	db *sqlx.DB
}

func NewAuthRepository(db *sqlx.DB) *AuthRepository {
	return &AuthRepository{
		db: db,
	}
}

func (r *AuthRepository) GetUserByEmail(email string) (*User, error) {
	var user User
	query := `SELECT id, store_id, email, password_hash, name, role, created_at, updated_at FROM users WHERE email = $1`
	err := r.db.Get(&user, query, email)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *AuthRepository) SignUp(user *User) error {
	query := `INSERT INTO users (id, store_id, email, password_hash, name, role, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
	_, err := r.db.Exec(query, user.ID, user.StoreID, user.Email, user.PasswordHash, user.Name, user.Role, user.CreatedAt, user.UpdatedAt)
	return err
}

func (r *AuthRepository) LogIn(user *User) (*AuthResponse, error) {
	// TODO: Implement JWT token generation
	return &AuthResponse{
		AccessToken: "mock-jwt-token",
		User: UserResponse{
			ID:    user.ID.String(),
			Email: user.Email,
			Name:  user.Name,
			Role:  UserRole(user.Role),
		},
	}, nil
}

