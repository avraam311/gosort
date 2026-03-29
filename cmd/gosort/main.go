package main

import (
	"fmt"
	"os"

	"github.com/avraam311/gosort/cmd/app"
	"github.com/avraam311/gosort/internal/flags"
	"github.com/avraam311/gosort/internal/sorter"
)

func main() {
	flags := flags.New()
	sorter, err := sorter.New(flags.Filename)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	app := app.New(sorter, flags)
	app.Run()
}
