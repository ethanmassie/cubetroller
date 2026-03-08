package utils

import "fmt"

// Panic if the error is non nil
func Must(err error, msg string) {
	if err != nil {
		fmt.Println(msg)
		panic(err)
	}
}
