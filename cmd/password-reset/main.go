package main

import (
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

func main() {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte("password"), 10)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(string(hashedPassword))
}
