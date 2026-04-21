package mocks

import (
	"errors"

	"github.com/yourname/go-fiber-template/internal/domain"
)

// UserRepositoryMock is a manual mock for domain.UserRepository.
// No third-party mock library required.
type UserRepositoryMock struct {
	Users map[uint]*domain.User
	seq   uint
}

func NewUserRepositoryMock() *UserRepositoryMock {
	return &UserRepositoryMock{Users: make(map[uint]*domain.User)}
}

func (m *UserRepositoryMock) FindAll(page, limit int) ([]domain.User, int64, error) {
	all := make([]domain.User, 0, len(m.Users))
	for _, u := range m.Users {
		all = append(all, *u)
	}
	return all, int64(len(all)), nil
}

func (m *UserRepositoryMock) FindByID(id uint) (*domain.User, error) {
	u, ok := m.Users[id]
	if !ok {
		return nil, errors.New("record not found")
	}
	return u, nil
}

func (m *UserRepositoryMock) FindByEmail(email string) (*domain.User, error) {
	for _, u := range m.Users {
		if u.Email == email {
			return u, nil
		}
	}
	return nil, errors.New("record not found")
}

func (m *UserRepositoryMock) Create(user *domain.User) error {
	m.seq++
	user.ID = m.seq
	m.Users[m.seq] = user
	return nil
}

func (m *UserRepositoryMock) Update(user *domain.User) error {
	if _, ok := m.Users[user.ID]; !ok {
		return errors.New("record not found")
	}
	m.Users[user.ID] = user
	return nil
}

func (m *UserRepositoryMock) Delete(id uint) error {
	if _, ok := m.Users[id]; !ok {
		return errors.New("record not found")
	}
	delete(m.Users, id)
	return nil
}
