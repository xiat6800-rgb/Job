package main

import "testing"

func TestNewUserValidation(t *testing.T) {
	if _, err := NewUser("", 20, "Tokyo"); err == nil {
		t.Fatal("expected empty-name error")
	}
	if _, err := NewUser("Ana", 20, "Tokyo"); err != nil {
		t.Fatal(err)
	}
}

func TestValueAndPointerSemantics(t *testing.T) {
	user, _ := NewUser("Ana", 20, "Tokyo")
	renameCopy(user)
	if user.Name != "Ana" {
		t.Fatal("function argument should be a copy")
	}
	renameByPointer(&user, "Rui")
	if user.Name != "Rui" {
		t.Fatal("pointer argument should update original")
	}
}
