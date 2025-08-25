package task3

import (
	"errors"
	"fmt"
)

// User struct untuk menyimpan data user
type User struct {
	ID   int
	Name string
}

type UserManager struct {
	users map[int]*User
}

func NewUserManager() *UserManager {
	return &UserManager{
		users: make(map[int]*User),
	}
}

//masukkan ID dan nama
func (um *UserManager) AddUser(id int, name string) error {
	if _, exists := um.users[id]; exists {
		return errors.New("error: ID tersebut sudah terdaftar")
	}
	
	um.users[id] = &User{
		ID:   id,
		Name: name,
	}
	
	fmt.Printf("User dengan ID %d dan nama '%s' berhasil ditambahkan\n", id, name)
	return nil
}

func (um *UserManager) GetUser(id int) (*User, error) {
	user, exists := um.users[id]
	if !exists {
		return nil, errors.New("error: user tidak ditemukan")
	}
	return user, nil
}

func (um *UserManager) DisplayUsers() {
	fmt.Println("\nDaftar User:")
	for id, user := range um.users {
		fmt.Printf("ID: %d, Nama: %s\n", id, user.Name)
	}
	fmt.Println()
}