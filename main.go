package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/tnurhidayah24/golang-migration/app"
	"github.com/tnurhidayah24/golang-migration/app/config"
	repo "github.com/tnurhidayah24/golang-migration/app/database/repo/auth"
	auth "github.com/tnurhidayah24/golang-migration/app/service/auth"
	"github.com/tnurhidayah24/golang-migration/app/utils"
	"golang.org/x/term"
)

func main() {
	if len(os.Args) > 1 {
		cfg, err := config.LoadDatabase()
		if err != nil {
			log.Fatal(err)
		}
		if len(os.Args) == 4 && os.Args[1] == "set-role" {
			db, err := utils.ConnectDB(cfg)
			if err != nil {
				log.Fatal(err)
			}
			if err := auth.SetRole(context.Background(), repo.New(db), os.Args[2], os.Args[3]); err != nil {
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
		db, err := utils.ConnectDB(cfg)
		if err != nil {
			log.Fatal(err)
		}
		if err := auth.CreateUser(context.Background(), repo.New(db), os.Args[2], password); err != nil {
			log.Fatal(err)
		}
		fmt.Println("User created")
		return
	}
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	a, err := app.New(cfg)
	if err != nil {
		log.Fatal(err)
	}
	if err := a.Run(); err != nil {
		log.Fatal(err)
	}
}
