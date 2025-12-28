package usermanagement

import "errors"

type User struct {
	Id   int
	Name string
}

type UserManager struct {
	Users map[int]*User
}

func NewUserManager() *UserManager {
	return &UserManager{
		Users: make(map[int]*User),
	}
}

func (um *UserManager) AddUser(u *User) error {
	if _, ok := um.Users[u.Id]; ok {
		return errors.New("User sudah terdaftar")
	}
	um.Users[u.Id] = u
	return nil
}

func (um *UserManager) GetUser(id int) (*User, error) {
	user, ok := um.Users[id]
	if !ok {
		return nil, errors.New("User Tidak Ada")
	}
	return user, nil
}
