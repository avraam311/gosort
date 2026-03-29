package app

import (
	"fmt"
	"os"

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
		if err := a.sorter.IgnoreTrailingBlanks(); err != nil {
			fmt.Fprintf(os.Stderr, "ignore trailing blanks error: %v\n", err)
		}
	}

	if a.flags.FlagU {
		if err := a.sorter.UniqueStrings(); err != nil {
			fmt.Fprintf(os.Stderr, "unique strings error: %v\n", err)
		}
	}

	if err := a.sorter.SimpleSort(); err != nil {
		fmt.Fprintf(os.Stderr, "simple sort error: %v\n", err)
	}

	if a.flags.FlagK != 1 && (!a.flags.FlagM && !a.flags.FlagN) {
		if err := a.sorter.SortByColumn(a.flags.FlagK); err != nil {
			fmt.Fprintf(os.Stderr, "sort by column error: %v\n", err)
		}
	}

	if (a.flags.FlagH && a.flags.FlagM) || (a.flags.FlagM && a.flags.FlagN) || (a.flags.FlagH && a.flags.FlagN) {
		fmt.Println("флаги -M, -h, -n несовместимы")
		return
	}

	if a.flags.FlagH {
		if err := a.sorter.SortHumanReadableSizes(); err != nil {
			fmt.Fprintf(os.Stderr, "human readable sizes sort error: %v\n", err)
		}
	}

	if a.flags.FlagM {
		if err := a.sorter.SortByMonth(a.flags.FlagK); err != nil {
			fmt.Fprintf(os.Stderr, "month sort error: %v\n", err)
		}
	}

	if a.flags.FlagN {
		if err := a.sorter.SortByNumericValue(a.flags.FlagK); err != nil {
			fmt.Fprintf(os.Stderr, "numeric sort error: %v\n", err)
		}
	}

	if a.flags.FlagR {
		if err := a.sorter.ReversedSort(); err != nil {
			fmt.Fprintf(os.Stderr, "reverse sort error: %v\n", err)
		}
	}

	if err := a.sorter.WriteResult(os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "error writing result: %v\n", err)
	}
}
