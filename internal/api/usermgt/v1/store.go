package api_usermgt_v1

import (
	"sync"

	usermgtV1 "github.com/viqueen/grpc-playground/api/go-sdk/usermgt/v1"
)

type userStore struct {
	mu    sync.RWMutex
	users map[string]*usermgtV1.User
}

func newUserStore() *userStore {
	return &userStore{
		users: make(map[string]*usermgtV1.User),
	}
}

func (s *userStore) Create(user *usermgtV1.User) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.users[user.Id] = user
}

func (s *userStore) Get(id string) (*usermgtV1.User, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	user, ok := s.users[id]
	return user, ok
}

func (s *userStore) List() []*usermgtV1.User {
	s.mu.RLock()
	defer s.mu.RUnlock()

	users := make([]*usermgtV1.User, 0, len(s.users))
	for _, user := range s.users {
		users = append(users, user)
	}
	return users
}
