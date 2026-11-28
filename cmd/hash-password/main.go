package main

import (
	"fmt"
	"io"
	"os"

	authpassword "github.com/MAMUER/project/internal/auth/password"
)

func main() {
	plain, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, "hash-password: read stdin:", err)
		os.Exit(1)
	}

	hash, err := authpassword.HashArgon2id(string(plain))
	if err != nil {
		fmt.Fprintln(os.Stderr, "hash-password:", err)
		os.Exit(1)
	}

	fmt.Print(hash)
}
