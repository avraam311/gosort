package app

import (
	"fmt"

	"github.com/avraam311/gosort/internal/flags"
	"github.com/avraam311/gosort/internal/sorter"
)

type App struct {
	sorter *sorter.Sorter
	flags  *flags.Flags
}

func New(sort *sorter.Sorter, flags *flags.Flags) *App {
	return &App{
		sorter: sort,
		flags:  flags,
	}
}

func (a *App) Run() {
	if a.flags.FlagC {
		res := a.sorter.CheckIfSorted()
		fmt.Print(res)
		return
	}

	if a.flags.FlagB {
		a.sorter.IgnoreTrailingBlanks()
	}

	if a.flags.FlagU {
		a.sorter.UniqueStrings()
	}

	a.sorter.SimpleSort()

	if a.flags.FlagK != 1 && (!a.flags.FlagM && !a.flags.FlagN) {
		a.sorter.SortByColumn(a.flags.FlagK)
	}

	if (a.flags.FlagH && a.flags.FlagM) || (a.flags.FlagM && a.flags.FlagN) || (a.flags.FlagH && a.flags.FlagN) {
		fmt.Println("флаги -M, -h, -n несовместимы")
		return
	}

	if a.flags.FlagH {
		a.sorter.SortHumanReadableSizes()
	}

	if a.flags.FlagM {
		a.sorter.SortByMonth(a.flags.FlagK)
	}

	if a.flags.FlagN {
		a.sorter.SortByNumericValue(a.flags.FlagK)
	}

	if a.flags.FlagR {
		a.sorter.ReversedSort()
	}

	a.sorter.PrintResult()
}
