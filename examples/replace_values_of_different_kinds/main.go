package main

import (
	"fmt"

	"github.com/snorwin/jsonpatch/v2"
)

type Person struct {
	Name    string      `json:"name"`
	Contact interface{} `json:"contact"`
}

type Contact struct {
	Email string `json:"email"`
	Phone string `json:"phone"`
}

func main() {
	original := &Person{
		Name:    "John Doe",
		Contact: "john.doe@example.com",
	}
	updated := &Person{
		Name:    "John Doe",
		Contact: Contact{Email: "john.doe@example.com", Phone: "+41 00 000 00 00"},
	}

	patch, _ := jsonpatch.CreateJSONPatch(updated, original, jsonpatch.ReplaceOnKindMismatch())
	fmt.Println(patch.String())
}
