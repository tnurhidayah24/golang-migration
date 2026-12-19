package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
	"github.com/tnurhidayah24/golang-migration/app"
	repo "github.com/tnurhidayah24/golang-migration/app/database/repo/auth"
	auth "github.com/tnurhidayah24/golang-migration/app/graphql/resolver/auth"
	"github.com/tnurhidayah24/golang-migration/app/utils"
	"golang.org/x/term"
)

func main() {
	if err := godotenv.Load(".env"); err != nil && !os.IsNotExist(err) {
		log.Fatal(err)
	}
	if len(os.Args) > 1 {
		if len(os.Args) == 4 && os.Args[1] == "set-role" {
			email := strings.ToLower(strings.TrimSpace(os.Args[2]))
			role := strings.TrimSpace(os.Args[3])
			if email == "" || role == "" {
				log.Fatal("usage: set-role EMAIL ROLE")
			}
			db, err := utils.ConnectDB()
			if err != nil {
				log.Fatal(err)
			}
			if err := repo.New(db).SetRole(context.Background(), email, role); err != nil {
				log.Fatal(err)
			}
			fmt.Println("Role updated")
			return
		}
		if len(os.Args) != 3 || os.Args[1] != "create-user" {
			log.Fatal("usage: create-user EMAIL | set-role EMAIL ROLE")
		}
		fmt.Print("Password (15-256 bytes): ")
		password, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Println()
		if err != nil {
			log.Fatal(err)
		}
		db, err := utils.ConnectDB()
		if err != nil {
			log.Fatal(err)
		}
		if err := auth.CreateUser(context.Background(), repo.New(db), os.Args[2], password); err != nil {
			log.Fatal(err)
		}
		fmt.Println("User created")
		return
	}
	a := &app.App{}
	a.Initialize()
	a.Run()
}
