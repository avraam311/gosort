package sorter

import (
	"reflect"
	"strings"
	"testing"
)

func TestSimpleSort(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name     string
		input    []string
		expected []string
	}{
		{
			name:     "empty slice",
			input:    []string{},
			expected: []string{},
		},
		{
			name:     "one element",
			input:    []string{"one"},
			expected: []string{"one"},
		},
		{
			name:     "multiple elements",
			input:    []string{"banana", "apple", "orange"},
			expected: []string{"apple", "banana", "orange"},
		},
		{
			name:     "mixed case",
			input:    []string{"Banana", "apple", "Orange"},
			expected: []string{"Banana", "Orange", "apple"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := &Sorter{Rows: append([]string{}, tc.input...)}
			s.SimpleSort()
			if !reflect.DeepEqual(s.Rows, tc.expected) {
				t.Errorf("SimpleSort() = %v, want %v", s.Rows, tc.expected)
			}
		})
	}
}

func TestReversedSort(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name     string
		input    []string
		expected []string
	}{
		{
			name:     "empty slice",
			input:    []string{},
			expected: []string{},
		},
		{
			name:     "one element",
			input:    []string{"one"},
			expected: []string{"one"},
		},
		{
			name:     "multiple elements",
			input:    []string{"apple", "orange", "banana"},
			expected: []string{"banana", "orange", "apple"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := &Sorter{Rows: append([]string{}, tc.input...)}
			s.ReversedSort()
			if !reflect.DeepEqual(s.Rows, tc.expected) {
				t.Errorf("ReversedSort() = %v, want %v", s.Rows, tc.expected)
			}
		})
	}
}

func TestUniqueStrings(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name     string
		input    []string
		expected []string
	}{
		{
			name:     "empty slice",
			input:    []string{},
			expected: []string{},
		},
		{
			name:     "one element",
			input:    []string{"one"},
			expected: []string{"one"},
		},
		{
			name:     "multiple elements, no duplicates",
			input:    []string{"apple", "banana", "orange"},
			expected: []string{"apple", "banana", "orange"},
		},
		{
			name:     "multiple elements, some duplicates",
			input:    []string{"apple", "banana", "apple", "orange", "banana"},
			expected: []string{"apple", "banana", "orange"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := &Sorter{Rows: append([]string{}, tc.input...)}
			s.UniqueStrings()
			if !reflect.DeepEqual(s.Rows, tc.expected) {
				t.Errorf("UniqueStrings() = %v, want %v", s.Rows, tc.expected)
			}
		})
	}
}

func TestSortByColumn(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name     string
		input    []string
		column   int
		expected []string
	}{
		{
			name:     "empty slice",
			input:    []string{},
			column:   1,
			expected: []string{},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := &Sorter{Rows: append([]string{}, tc.input...)}
			s.SortByColumn(tc.column)
			if !reflect.DeepEqual(s.Rows, tc.expected) {
				t.Errorf("SortByKeyColumn(%d) = %v, want %v", tc.column, s.Rows, tc.expected)
			}
		})
	}
}

func TestSortByNumericValue(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name     string
		input    []string
		column   int
		expected []string
	}{
		{
			name:     "empty slice",
			input:    []string{},
			column:   1,
			expected: []string{},
		},
		{
			name:     "one element",
			input:    []string{"10 apple"},
			column:   1,
			expected: []string{"10 apple"},
		},
		{
			name:     "multiple elements",
			input:    []string{"10 apple", "2 orange", "5 banana"},
			column:   1,
			expected: []string{"2 orange", "5 banana", "10 apple"},
		},
		{
			name:     "multiple elements 2",
			input:    []string{"10", "2", "1", "20"},
			column:   1,
			expected: []string{"1", "2", "10", "20"},
		},
		{
			name:     "column index out of bounds",
			input:    []string{"10 apple", "2 orange"},
			column:   3,
			expected: []string{"10 apple", "2 orange"},
		},
		{
			name:     "non-numeric data",
			input:    []string{"10 apple", "abc orange", "5 banana"},
			column:   1,
			expected: []string{"5 banana", "10 apple", "abc orange"},
		},
		{
			name:     "Sort by second column",
			input:    []string{"apple 10", "orange 2", "banana 5"},
			column:   2,
			expected: []string{"orange 2", "banana 5", "apple 10"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := &Sorter{Rows: append([]string{}, tc.input...)}
			s.SortByNumericValue(tc.column)
			if !reflect.DeepEqual(s.Rows, tc.expected) {
				t.Errorf("SortNumericByColumn(%d) = %v, want %v", tc.column, s.Rows, tc.expected)
			}
		})
	}
}

func TestIgnoreTrailingBlanks(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name     string
		input    []string
		expected []string
	}{
		{
			name:     "empty slice",
			input:    []string{},
			expected: []string{},
		},
		{
			name:     "one element",
			input:    []string{"apple   "},
			expected: []string{"apple"},
		},
		{
			name:     "multiple elements",
			input:    []string{"banana   ", "apple", "orange  "},
			expected: []string{"banana", "apple", "orange"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := &Sorter{Rows: append([]string{}, tc.input...)}
			s.IgnoreTrailingBlanks()
			if !reflect.DeepEqual(s.Rows, tc.expected) {
				t.Errorf("SortIgnoreTrailingBlanks() = %v, want %v", s.Rows, tc.expected)
			}
		})
	}
}

func TestHumanSizeToBytes(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name        string
		input       string
		expected    float64
		shouldPanic bool
	}{
		{
			name:        "bytes",
			input:       "100",
			expected:    100,
			shouldPanic: false,
		},
		{
			name:        "kilobytes",
			input:       "1K",
			expected:    1024,
			shouldPanic: false,
		},
		{
			name:        "megabytes",
			input:       "1M",
			expected:    1024 * 1024,
			shouldPanic: false,
		},
		{
			name:        "gigabytes",
			input:       "1G",
			expected:    1024 * 1024 * 1024,
			shouldPanic: false,
		},
		{
			name:        "invalid unit",
			input:       "1X",
			shouldPanic: true,
		},
		{
			name:        "invalid number",
			input:       "abc",
			shouldPanic: true,
		},
		{
			name:        "decimal number",
			input:       "1.5K",
			expected:    1.5 * 1024,
			shouldPanic: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if tc.shouldPanic {
				defer func() {
					if r := recover(); r == nil {
						t.Errorf("humanSizeToBytes(%q) should have panicked", tc.input)
					}
				}()
			}

			result := humanSizeToBytes(tc.input)
			if !tc.shouldPanic && result != tc.expected {
				t.Errorf("humanSizeToBytes(%q) = %v, want %v", tc.input, result, tc.expected)
			}
		})
	}
}

func TestSortHumanReadableSizes(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name     string
		input    []string
		expected []string
	}{
		{
			name:     "empty slice",
			input:    []string{},
			expected: []string{},
		},
		{
			name:     "one element",
			input:    []string{"1K"},
			expected: []string{"1K"},
		},
		{
			name:     "multiple elements",
			input:    []string{"10M", "1K", "1G"},
			expected: []string{"1K", "10M", "1G"},
		},
		{
			name:     "invalid sizes",
			input:    []string{"10M", "1K", "invalid"},
			expected: []string{"10M", "1K", "invalid"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := &Sorter{Rows: append([]string{}, tc.input...)}
			defer func() {
				if r := recover(); r != nil && strings.Contains(r.(string), "Unknown unit") {
					return
				}
			}()
			s.SortHumanReadableSizes()
			if !reflect.DeepEqual(s.Rows, tc.expected) {
				t.Errorf("SortHumanReadableSizes() = %v, want %v", s.Rows, tc.expected)
			}
		})
	}
}

func TestSortByMonth(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		rows     []string
		column   int
		expected []string
	}{
		{
			name:     "simple sorting",
			rows:     []string{"Jan 2024", "Feb 2024", "Mar 2024"},
			column:   1,
			expected: []string{"Jan 2024", "Feb 2024", "Mar 2024"},
		},
		{
			name:     "simple sorting 2",
			rows:     []string{"Feb", "Jan", "Mar", "Dec"},
			column:   1,
			expected: []string{"Jan", "Feb", "Mar", "Dec"},
		},
		{
			name:     "out-of-bounds column",
			rows:     []string{"Jan 2024", "Feb 2024"},
			column:   3,
			expected: []string{"Jan 2024", "Feb 2024"},
		},
		{
			name:     "missing values",
			rows:     []string{"Jan 2024", "", "Mar 2024"},
			column:   1,
			expected: []string{"", "Jan 2024", "Mar 2024"},
		},
		{
			name:     "invalid format",
			rows:     []string{"Feb 2024", "Aprl 2024", "Mar 2024"},
			column:   1,
			expected: []string{"Feb 2024", "Mar 2024", "Aprl 2024"},
		},
		{
			name:     "repeated values",
			rows:     []string{"Jan 2024", "Jan 2024", "Mar 2024"},
			column:   1,
			expected: []string{"Jan 2024", "Jan 2024", "Mar 2024"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			sorter := &Sorter{Rows: tt.rows}
			sorter.SortByMonth(tt.column)
			if !reflect.DeepEqual(sorter.Rows, tt.expected) {
				t.Errorf("SortByMonth() = %v, want %v", sorter.Rows, tt.expected)
			}
		})
	}
}

func TestCheckIfSorted(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name     string
		input    []string
		expected string
	}{
		{
			name:     "empty slice",
			input:    []string{},
			expected: "",
		},
		{
			name:     "one element",
			input:    []string{"one"},
			expected: "",
		},
		{
			name:     "sorted elements",
			input:    []string{"apple", "banana", "orange"},
			expected: "",
		},
		{
			name:     "unsorted elements",
			input:    []string{"banana", "apple", "orange"},
			expected: "неправильный порядок: apple\n",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := &Sorter{Rows: tc.input}
			res := s.CheckIfSorted()
			if !(res == tc.expected) {
				t.Errorf("CheckIfSorted() = %v, want %v", res, tc.expected)
			}
		})
	}
}
