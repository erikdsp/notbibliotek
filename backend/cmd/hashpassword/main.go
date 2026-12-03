package main

import (
	"fmt"
	"log"
	"os"

	"github.com/alexedwards/argon2id"
	"golang.org/x/term"
)

func main() {
	fmt.Fprint(os.Stderr, "Enter password: ")

	password, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(os.Stderr)
	if err != nil {
		log.Fatal(err)
	}

	if len(password) == 0 {
		log.Fatal("Password must not be empty")
	}

	params := &argon2id.Params{
		Memory:      64 * 1024,
		Iterations:  3,
		Parallelism: 1,
		SaltLength:  16,
		KeyLength:   32,
	}

	hash, err := argon2id.CreateHash(string(password), params)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(hash)
}
