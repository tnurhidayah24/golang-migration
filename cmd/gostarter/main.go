package main

import (
	"fmt"
	"os"

	"github.com/tnurhidayah24/golang-migration/app/generator"
)

func main() {
	if err := generator.GoStarter(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
