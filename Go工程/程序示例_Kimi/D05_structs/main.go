package main

import (
	"errors"
	"fmt"
)

type Address struct {
	City string
}

type User struct {
	Name    string
	Age     int
	Address Address
}

type Order struct {
	ID     string
	Buyer  User
	Amount float64
}

func NewUser(name string, age int, city string) (User, error) {
	if name == "" {
		return User{}, errors.New("name is required")
	}
	if age < 0 || age > 130 {
		return User{}, fmt.Errorf("invalid age %d", age)
	}
	return User{Name: name, Age: age, Address: Address{City: city}}, nil
}

func renameCopy(user User) {
	user.Name = "changed only in local copy"
}

func renameByPointer(user *User, name string) {
	user.Name = name
}

func main() {
	user, err := NewUser("Ana", 28, "Tokyo")
	if err != nil {
		panic(err)
	}
	original := user
	renameCopy(user)
	renameByPointer(&user, "Rui")
	fmt.Printf("original copy: %+v\n", original)
	fmt.Printf("pointer receiver target: %+v\n", user)
	order := Order{ID: "A-100", Buyer: original, Amount: 120.5}
	fmt.Printf("order: %+v\n", order)
}
