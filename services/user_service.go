package services

import (
	"sync"

	"go-microservice/models"
)

// UserService provides thread-safe in-memory CRUD operations for users.
type UserService struct {
	mu     sync.RWMutex
	users  map[int]models.User
	nextID int
}

// NewUserService creates a new UserService with an initialized store.
func NewUserService() *UserService {
	return &UserService{
		users:  make(map[int]models.User),
		nextID: 1,
	}
}

// GetAll returns a slice of all stored users.
func (s *UserService) GetAll() []models.User {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]models.User, 0, len(s.users))
	for _, u := range s.users {
		result = append(result, u)
	}
	return result
}

// GetByID returns a user by ID and a boolean indicating whether it was found.
func (s *UserService) GetByID(id int) (models.User, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	u, ok := s.users[id]
	return u, ok
}

// Create stores a new user, assigns a unique non-zero ID, and returns the saved user.
func (s *UserService) Create(u models.User) models.User {
	s.mu.Lock()
	defer s.mu.Unlock()

	u.ID = s.nextID
	s.nextID++
	s.users[u.ID] = u
	return u
}

// Update replaces an existing user's fields by ID.
func (s *UserService) Update(id int, u models.User) (models.User, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.users[id]; !ok {
		return models.User{}, false
	}
	u.ID = id
	s.users[id] = u
	return u, true
}

// Delete removes a user by ID and returns true if the user existed.
func (s *UserService) Delete(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.users[id]; !ok {
		return false
	}
	delete(s.users, id)
	return true
}
