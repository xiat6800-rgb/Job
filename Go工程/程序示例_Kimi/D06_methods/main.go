package main

import "fmt"

type User struct {
	Name string
	Age  int
}

func (u User) Label() string {
	return fmt.Sprintf("%s (%d)", u.Name, u.Age)
}

func (u User) withAge(age int) User {
	u.Age = age
	return u
}

func (u *User) Rename(name string) {
	u.Name = name
}

type Labeler interface {
	Label() string
}

type Renamer interface {
	Rename(string)
}

var _ Labeler = User{}
var _ Renamer = (*User)(nil)

func main() {
	user := User{Name: "Ana", Age: 20}
	updated := user.withAge(21)
	fmt.Println("value method:", user.Label())
	fmt.Println("returned copy:", updated.Label())
	fmt.Println("original after value method:", user.Label())
	user.Rename("Rui")
	fmt.Println("after pointer method:", user.Label())

	_, valueCanRename := any(User{}).(Renamer)
	_, pointerCanRename := any(&User{}).(Renamer)
	fmt.Printf("method sets: User Renamer=%v, *User Renamer=%v\n", valueCanRename, pointerCanRename)
}
