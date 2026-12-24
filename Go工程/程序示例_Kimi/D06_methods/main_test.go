package main

import "testing"

func TestMethodSets(t *testing.T) {
	if _, ok := any(User{}).(Renamer); ok {
		t.Fatal("value method set should not include pointer receiver method")
	}
	if _, ok := any(&User{}).(Renamer); !ok {
		t.Fatal("pointer method set should include pointer receiver method")
	}
	if _, ok := any(&User{}).(Labeler); !ok {
		t.Fatal("pointer method set should include value receiver method")
	}
}

func TestReceiverEffects(t *testing.T) {
	user := User{Name: "Ana", Age: 20}
	updated := user.withAge(30)
	if user.Age != 20 || updated.Age != 30 {
		t.Fatal("value receiver should work on a copy")
	}
	user.Rename("Rui")
	if user.Name != "Rui" {
		t.Fatal("pointer receiver should update original")
	}
}
