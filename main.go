package main

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"os"
)

// struct user
type User struct {
	fName string
	lName string
	email string
	pass  string
}

// ini variabel global untuk menampung seluruh user yg terdaftar
var users []User

// func encrip pass
func hashPass(pass string) string {
	hash := md5.Sum([]byte(pass))
	return hex.EncodeToString(hash[:])
}

func pause() {
	fmt.Println()
	fmt.Println("Tekan ENTER untuk kembali . . .")
	// ini kalo di enter menjalankan perintah yg di bawahnya
	fmt.Scanln()
}

// menu utama
func menu() {
	for {
		var pilih int
		fmt.Println("=== Auth System ===")
		fmt.Println("1. Registrasi")
		fmt.Println("2. Login")
		fmt.Println("3. Forgot Password")
		fmt.Println("4. Exit")
		fmt.Print("Pilih : ")
		fmt.Scan(&pilih)

		switch pilih {
		case 1:
			register()
		case 2:
			login()
		case 3:
			forgotPass()
		case 4:
			fmt.Println("Terima kasih . . .")
			os.Exit(0)
		default:
			fmt.Println("Menu tidak tersedia Boszz . . .")
		}
	}
}

// sesion regis
func register() {
	// varaiabel user dengan struck user sementara di sesion ini
	var usr User

	// ini variabel sementara untuk konfirmasi pass
	var cPass string

	fmt.Println("=== Registrasi ===")
	fmt.Print("First name : ")
	fmt.Scan(&usr.fName)

	fmt.Print("Last name : ")
	fmt.Scan(&usr.lName)

	fmt.Print("Email : ")
	fmt.Scan(&usr.email)

	//ngeloop ini variabel user global untuk ngecek apakah email sudah di terdaftar apa belum
	for i := 0; i < len(users); i++ {
		// kalo variabel user global dan variabel user sementara sama, lempar pesan dan kembalikan ke sesion regis awal
		if users[i].email == usr.email {
			fmt.Println("Email sudah terdaftar")
			register()
			return
		}
	}

	fmt.Print("Password : ")
	fmt.Scan(&usr.pass)

	fmt.Print("Comfirm Password : ")
	fmt.Scan(&cPass)

	if usr.pass != cPass {
		fmt.Println("Password tidak sama")
		pause()
		register()
		return
	}

	usr.pass = hashPass(usr.pass)

	users = append(users, usr)

	fmt.Println()
	fmt.Println("Register Berhasil . . .")
	pause()
	login()
}

// sesion login
func login() {
	// variabel sementara untuk menampung input user
	var email string
	var pass string

	fmt.Println("=== Login ===")

	fmt.Print("Email : ")
	fmt.Scan(&email)

	fmt.Print("Password : ")
	fmt.Scan(&pass)

	pass = hashPass(pass)

	// kalo hasil input user ada di variabel user global sementara di alihkan ke dashboard
	for i := 0; i < len(users); i++ {
		if users[i].email == email && users[i].pass == pass {
			fmt.Println("Login Berhasil")
			pause()
			dashboard()
			return
		}
	}
	fmt.Println("Email atau Password salah . . .")
	pause()
}

// sesion lupa password
func forgotPass() {
	var email string
	var pass string
	var cPass string

	fmt.Println("=== Forgot Password ===")

	fmt.Print("Email : ")
	fmt.Scan(&email)

	for i := 0; i < len(users); i++ {
		if users[i].email == email {
			fmt.Print("Password Baru : ")
			fmt.Scan(&pass)

			fmt.Print("Comfirm Password : ")
			fmt.Scan(&cPass)

			if pass != cPass {
				fmt.Println("Password tidak sama")
				pause()
				forgotPass()
				return
			}

			users[i].pass = hashPass(pass)

			fmt.Println("Password berhasil di ubah . . .")
			pause()
			login()
			return
		}
	}
}

// sesion dashboard
func dashboard() {
	for {
		var pilih int

		fmt.Println("=== DASHBOARD ===")
		fmt.Println("1. Lihat User")
		fmt.Println("2. Logout")
		fmt.Println("3. Exit")
		fmt.Print("Pilih : ")
		fmt.Scan(&pilih)

		switch pilih {
		case 1:
			showUser()
		case 2:
			fmt.Println("LogOut berhasil . . .")
			pause()
			menu()
		case 3:
			fmt.Println("Terima Kasih . . .")
			os.Exit(0)
		default:
			fmt.Println("Pilihan tidak tersedia . . .")
			pause()
			dashboard()
		}
	}

}

// sesion nampilih seluruh user yg terdaftar
func showUser() {
	fmt.Println("=== DAFTAR USERS ===")

	for i := 0; i < len(users); i++ {
		fmt.Println("User ", i+1)
		fmt.Println("Nama		: ", users[i].fName, users[i].lName)
		fmt.Println("Email		: ", users[i].email)
		fmt.Println("Password	: ", users[i].pass)
		fmt.Println("-------------------------------------------------")
	}
	pause()
	dashboard()
}

func main() {
	menu()
}
