package main

import (
	"fmt"
	"os"
)

type user struct {
	fName string
	lName string
	email string
	pass  string
}

var users []user

func main() {
	var pilih int
	for {
		fmt.Println("Auth System")
		fmt.Println("1. Registrasi")
		fmt.Println("2. Login")
		fmt.Println("3. Forgot Password")
		fmt.Println("4. Exit")
		fmt.Print("pilih : ")
		fmt.Scan(&pilih)

		if pilih == 1 {
			//regis()
		} else if pilih == 2 {
			//login()
		} else if pilih == 3 {
			//fPass()
		} else if pilih == 4 {
			fmt.Println("Terima kasih . . .")
			os.Exit(0)
		} else {
			fmt.Println()
		}
	}
}
