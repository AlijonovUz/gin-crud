package store

import "sync"

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}

type UserStore struct {
	Mu     sync.Mutex
	Users  []User
	NextID int
}

func NewUserStore() *UserStore {
	return &UserStore{
		Users:  []User{},
		NextID: 1,
	}
}
