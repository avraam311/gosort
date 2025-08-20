package flags

import (
	"github.com/spf13/pflag"
)

type Flags struct {
	FlagK    int
	FlagN    bool
	FlagR    bool
	FlagU    bool
	FlagB    bool
	FlagM    bool
	FlagC    bool
	FlagH    bool
	Filename string
}

func New() *Flags {
	flagK := pflag.IntP("k", "k", 1, "sort by column")
	flagN := pflag.BoolP("n", "n", false, "sort by numeric value")
	flagR := pflag.BoolP("r", "r", false, "sort in reverse order")
	flagU := pflag.BoolP("u", "u", false, "print only unique")
	flagM := pflag.BoolP("M", "M", false, "sort by month")
	flagB := pflag.BoolP("b", "b", false, "ignore trailing blanks")
	flagC := pflag.BoolP("c", "c", false, "check is sorted")
	flagH := pflag.BoolP("h", "h", false, "sort by numeric value based on suffixes")
	pflag.Parse()
	fileName := pflag.Arg(0)

	flags := Flags{
		FlagK:    *flagK,
		FlagN:    *flagN,
		FlagR:    *flagR,
		FlagU:    *flagU,
		FlagB:    *flagB,
		FlagM:    *flagM,
		FlagC:    *flagC,
		FlagH:    *flagH,
		Filename: fileName,
	}

	return &flags
}
