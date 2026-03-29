package sorter

import (
	"bufio"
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

func New(fileName string) (*Sorter, error) {
	rows, err := getRows(fileName)
	if err != nil {
		return nil, fmt.Errorf("failed to read input: %w", err)
	}
	return &Sorter{
		Rows: rows,
	}, nil
}

func (s *Sorter) SimpleSort() error {
	sort.Slice(s.Rows, func(i, j int) bool {
		return s.Rows[i] < s.Rows[j]
	})
	return nil
}

func (s *Sorter) ReversedSort() error {
	slices.Reverse(s.Rows)
	return nil
}

func (s *Sorter) UniqueStrings() error {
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
	return nil
}

func (s *Sorter) SortByColumn(column int) error {
	position := column - 1

	sort.SliceStable(s.Rows, func(i, j int) bool {
		fieldsI := strings.Fields(s.Rows[i])
		fieldsJ := strings.Fields(s.Rows[j])

		if len(fieldsI) <= position || len(fieldsJ) <= position {
			return len(fieldsI) <= position && len(fieldsJ) > position
		}

		return fieldsI[position] < fieldsJ[position]
	})
	return nil
}

func (s *Sorter) SortByNumericValue(column int) error {
	position := column - 1
	if len(s.Rows) == 0 {
		return nil
	}
	firstFields := strings.Fields(s.Rows[0])
	if position < 0 || position >= len(firstFields) {
		return nil
	}

	sort.SliceStable(s.Rows, func(i, j int) bool {
		fieldsI := strings.Fields(s.Rows[i])
		fieldsJ := strings.Fields(s.Rows[j])

		if len(fieldsI) <= position {
			return true
		}
		if len(fieldsJ) <= position {
			return false
		}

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
	return nil
}

func trimTrailingBlanks(str string) string {
	return strings.TrimRightFunc(str, unicode.IsSpace)
}

func (s *Sorter) IgnoreTrailingBlanks() error {
	for i := 0; i < len(s.Rows); i++ {
		s.Rows[i] = trimTrailingBlanks(s.Rows[i])
	}
	return nil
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
	"K": float64(KiB),
	"M": float64(MiB),
	"G": float64(GiB),
	"T": float64(TiB),
	"P": float64(PiB),
	"E": float64(EiB),
	"Z": float64(ZiB),
	"Y": float64(YiB),
}

func humanSizeToBytes(sizeStr string) (float64, error) {
	re := regexp.MustCompile(`^(\d+(?:\.\d+)?)(K|M|G|T|P|E|Z|Y)?$`)
	match := re.FindStringSubmatch(sizeStr)

	if match == nil {
		return 0, fmt.Errorf("invalid format for size string '%s'", sizeStr)
	}

	numStr := match[1]
	suffix := match[2]

	num, err := strconv.ParseFloat(numStr, 64)
	if err != nil {
		return 0, fmt.Errorf("failed to parse number '%s': %w", numStr, err)
	}

	if suffix == "" {
		return num, nil
	}

	multiplier, ok := unitsMap[suffix]
	if !ok {
		return 0, fmt.Errorf("unknown unit '%s'", suffix)
	}
	return num * multiplier, nil
}

func (s *Sorter) SortHumanReadableSizes() error {
	temp := make([]struct {
		row  string
		size float64
		err  error
	}, len(s.Rows))

	for i, row := range s.Rows {
		size, parseErr := humanSizeToBytes(row)
		temp[i] = struct {
			row  string
			size float64
			err  error
		}{row: row, size: size, err: parseErr}
	}

	sort.SliceStable(temp, func(i, j int) bool {
		if temp[i].err != nil && temp[j].err != nil {
			return temp[i].row < temp[j].row
		}
		if temp[i].err != nil {
			return false
		}
		if temp[j].err != nil {
			return true
		}
		return temp[i].size < temp[j].size
	})

	for i, item := range temp {
		s.Rows[i] = item.row
	}
	return nil
}

func (s *Sorter) CheckIfSorted() string {
	for i := 0; i < len(s.Rows)-1; i++ {
		if s.Rows[i+1] < s.Rows[i] {
			return fmt.Sprintf("неправильный порядок: %s\n", s.Rows[i+1])
		}
	}
	return ""
}

func (s *Sorter) SortByMonth(column int) error {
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
	return nil
}

func (s *Sorter) WriteResult(w io.Writer) error {
	for _, row := range s.Rows {
		fmt.Fprintln(w, row)
	}
	return nil
}

func getRows(fileName string) ([]string, error) {
	var r io.Reader

	if fileName == "" {
		r = os.Stdin
	} else {
		f, openErr := os.Open(fileName)
		if openErr != nil {
			return nil, openErr
		}
		defer f.Close()
		r = f
	}

	scanner := bufio.NewScanner(r)
	scanner.Split(bufio.ScanLines)

	var rows []string
	for scanner.Scan() {
		line := scanner.Text()
		rows = append(rows, line)
	}

	if scanErr := scanner.Err(); scanErr != nil {
		return nil, scanErr
	}

	return rows, nil
}
