package sorter

import (
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

type Sorter struct {
	Rows []string
}

func New(fileName string) *Sorter {
	rows := getRows(fileName)
	return &Sorter{
		Rows: rows,
	}
}

func (s *Sorter) SimpleSort() {
	sort.Slice(s.Rows, func(i, j int) bool {
		return s.Rows[i] < s.Rows[j]
	})
}

func (s *Sorter) ReversedSort() {
	slices.Reverse(s.Rows)
}

func (s *Sorter) UniqueStrings() {
	RowsUnique := make(map[string]struct{})

	for _, line := range s.Rows {
		RowsUnique[line] = struct{}{}
	}

	Rows := make([]string, 0, len(s.Rows))
	for k := range RowsUnique {
		Rows = append(Rows, k)
	}

	s.Rows = Rows
	sort.Slice(s.Rows, func(i, j int) bool {
		return s.Rows[i] < s.Rows[j]
	})
}

func (s *Sorter) SortByColumn(column int) {
	position := column - 1

	sort.SliceStable(s.Rows, func(i, j int) bool {
		fieldsI := strings.Fields(s.Rows[i])
		fieldsJ := strings.Fields(s.Rows[j])

		if len(fieldsI) <= position || len(fieldsJ) <= position {
			return len(fieldsI) <= position && len(fieldsJ) > position
		}

		return fieldsI[position] < fieldsJ[position]
	})
}

func (s *Sorter) SortByNumericValue(column int) {
	position := column - 1
	if len(s.Rows) == 0 || position < 0 || position >= len(strings.Fields(s.Rows[0])) {
		return
	}

	sort.SliceStable(s.Rows, func(i, j int) bool {
		fieldsI := strings.Fields(s.Rows[i])
		fieldsJ := strings.Fields(s.Rows[j])

		valI := fieldsI[position]
		valJ := fieldsJ[position]

		numI, errI := strconv.Atoi(valI)
		numJ, errJ := strconv.Atoi(valJ)

		switch {
		case errI == nil && errJ == nil:
			return numI < numJ
		case errI == nil:
			return true
		case errJ == nil:
			return false
		default:
			return valI < valJ
		}
	})
}

func trimTrailingBlanks(str string) string {
	return strings.TrimRightFunc(str, unicode.IsSpace)
}

func (s *Sorter) IgnoreTrailingBlanks() {
	for i := 0; i < len(s.Rows); i++ {
		s.Rows[i] = trimTrailingBlanks(s.Rows[i])
	}
}

const (
	KiB = 1 << 10
	MiB = 1 << 20
	GiB = 1 << 30
	TiB = 1 << 40
	PiB = 1 << 50
	EiB = 1 << 60
	ZiB = 1 << 70
	YiB = 1 << 80
)

var unitsMap = map[string]float64{
	"K": KiB,
	"M": MiB,
	"G": GiB,
	"T": TiB,
	"P": PiB,
	"E": EiB,
	"Z": ZiB,
	"Y": YiB,
}

func humanSizeToBytes(sizeStr string) float64 {
	re := regexp.MustCompile(`^(\d+(?:\.\d+)?)(K|M|G|T|P|E|Z|Y)?$`)
	match := re.FindStringSubmatch(sizeStr)

	if match == nil {
		panic(fmt.Sprintf("Invalid format for size string '%v'", sizeStr))
	}

	numStr := match[1]
	suffix := match[2]

	num, err := strconv.ParseFloat(numStr, 64)
	if err != nil {
		panic(err)
	}

	switch suffix {
	case "":
		return num
	default:
		multiplier, ok := unitsMap[suffix]
		if !ok {
			panic(fmt.Sprintf("Unknown unit '%v'", suffix))
		}
		return num * multiplier
	}
}

func (s *Sorter) SortHumanReadableSizes() {
	sort.SliceStable(s.Rows, func(i, j int) bool {
		sizeI := humanSizeToBytes(s.Rows[i])
		sizeJ := humanSizeToBytes(s.Rows[j])
		return sizeI < sizeJ
	})
}

func (s *Sorter) CheckIfSorted() string {
	for i := 0; i < len(s.Rows)-1; i++ {
		if s.Rows[i+1] < s.Rows[i] {
			return fmt.Sprintf("неправильный порядок: %s\n", s.Rows[i+1])
		}
	}
	return ""
}

func (s *Sorter) SortByMonth(column int) {
	if column > 0 {
		column--
	}

	monthOrder := map[string]int{
		"Jan": 0, "Feb": 1, "Mar": 2, "Apr": 3, "May": 4, "Jun": 5,
		"Jul": 6, "Aug": 7, "Sep": 8, "Oct": 9, "Nov": 10, "Dec": 11,
	}

	sort.SliceStable(s.Rows, func(i, j int) bool {
		getMonthIndex := func(row string) int {
			fields := strings.Fields(row)
			if len(fields) <= column {
				return -1
			}
			month := fields[column]
			if idx, exists := monthOrder[month]; exists {
				return idx
			}
			return -1
		}

		iIdx := getMonthIndex(s.Rows[i])
		jIdx := getMonthIndex(s.Rows[j])

		if s.Rows[i] == "" {
			return true
		}
		if s.Rows[j] == "" {
			return false
		}

		if iIdx == -1 && jIdx == -1 {
			return false
		}
		if iIdx == -1 {
			return false
		}
		if jIdx == -1 {
			return true
		}
		return iIdx < jIdx
	})
}

func (s *Sorter) PrintResult() {
	for _, row := range s.Rows {
		fmt.Println(row)
	}
}

func getRows(fileName string) []string {
	var data []byte
	var err error

	if fileName == "" {
		data, err = io.ReadAll(os.Stdin)
		if err != nil {
			fmt.Println("error reading from stdin")
			os.Exit(1)
		}
	} else {
		data, err = os.ReadFile(fileName)
		if err != nil {
			fmt.Println("error reading from file")
			os.Exit(1)
		}
	}

	rows := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	return rows
}
