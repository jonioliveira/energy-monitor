package repository

import (
	"context"

	"github.com/jonioliveira/go-energy-monitor/internal/domain"
)

// UserRepository defines the interface for user data access
// This is the PORT in hexagonal architecture
type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	GetByID(ctx context.Context, id int) (*domain.User, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	GetAll(ctx context.Context) ([]*domain.User, error)
	Update(ctx context.Context, user *domain.User) error
	Delete(ctx context.Context, id int) error
}
