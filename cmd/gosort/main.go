package main

import (
	"github.com/avraam311/gosort/cmd/app"
	"github.com/avraam311/gosort/internal/flags"
	"github.com/avraam311/gosort/internal/sorter"
)

func main() {
	flags := flags.New()
	sorter := sorter.New(flags.Filename)
	app := app.New(sorter, flags)
	app.Run()
}
