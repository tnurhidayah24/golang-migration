package main

import (
	"fmt"

	"github.com/tnurhidayah24/golang-migration/app"

	"github.com/joho/godotenv"
)

func init() {
	err := godotenv.Load(".env")
	if err != nil {
		fmt.Println(err)
	}
}

func main() {
	a := &app.App{}
	a.Initialize()
	a.Run()
}
