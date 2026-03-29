package sorter

import (
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestNew(t *testing.T) {
	t.Parallel()
	tmpFile, err := os.CreateTemp("", "testfile")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())

	_, err = tmpFile.WriteString("line1\nline2\n")
	if err != nil {
		t.Fatal(err)
	}
	tmpFile.Close()

	tests := []struct {
		name     string
		filename string
		wantErr  bool
	}{
		{"valid file", tmpFile.Name(), false},
		{"nonexistent file", "/nonexistent", true},
		{"empty stdin", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, err := New(tt.filename)
			if tt.wantErr {
				if err == nil {
					t.Error("New() should return error")
				}
				return
			}
			if err != nil {
				t.Errorf("New() error = %v", err)
				return
			}
			if tt.filename == tmpFile.Name() && len(s.Rows) != 2 {
				t.Errorf("New() wrong rows count = %d", len(s.Rows))
			}
		})
	}
}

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
			err := s.SimpleSort()
			if err != nil {
				t.Errorf("SimpleSort() error: %v", err)
			}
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
			err := s.ReversedSort()
			if err != nil {
				t.Errorf("ReversedSort() error: %v", err)
			}
			if !reflect.DeepEqual(s.Rows, tc.expected) {
				t.Errorf("ReversedSort() = %v, want %v", s.Rows, tc.expected)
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
		{
			name:     "simple column sort",
			input:    []string{"apple 2", "banana 1", "cherry 3"},
			column:   2,
			expected: []string{"banana 1", "apple 2", "cherry 3"},
		},
		{
			name:     "column out of bounds",
			input:    []string{"apple 2", "banana 1"},
			column:   3,
			expected: []string{"apple 2", "banana 1"}, // stable sort
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := &Sorter{Rows: append([]string{}, tc.input...)}
			err := s.SortByColumn(tc.column)
			if err != nil {
				t.Errorf("SortByColumn(%d) error: %v", tc.column, err)
			}
			if !reflect.DeepEqual(s.Rows, tc.expected) {
				t.Errorf("SortByColumn(%d) = %v, want %v", tc.column, s.Rows, tc.expected)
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
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := &Sorter{Rows: append([]string{}, tc.input...)}
			err := s.SortByNumericValue(tc.column)
			if err != nil {
				t.Errorf("SortByNumericValue(%d) error: %v", tc.column, err)
			}
			if !reflect.DeepEqual(s.Rows, tc.expected) {
				t.Errorf("SortByNumericValue(%d) = %v, want %v", tc.column, s.Rows, tc.expected)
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
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := &Sorter{Rows: append([]string{}, tc.input...)}
			err := s.IgnoreTrailingBlanks()
			if err != nil {
				t.Errorf("IgnoreTrailingBlanks() error: %v", err)
			}
			if !reflect.DeepEqual(s.Rows, tc.expected) {
				t.Errorf("IgnoreTrailingBlanks() = %v, want %v", s.Rows, tc.expected)
			}
		})
	}
}

func TestHumanSizeToBytes(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name     string
		input    string
		expected float64
		errMsg   string
	}{
		{
			name:     "bytes",
			input:    "100",
			expected: 100,
			errMsg:   "",
		},
		{
			name:     "kilobytes",
			input:    "1K",
			expected: 1024,
			errMsg:   "",
		},
		{
			name:     "invalid unit",
			input:    "1X",
			expected: 0,
			errMsg:   "invalid format",
		},
		{
			name:     "invalid format",
			input:    "1X!",
			expected: 0,
			errMsg:   "invalid format",
		},
		{
			name:     "invalid number",
			input:    "abc",
			expected: 0,
			errMsg:   "invalid format",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			result, err := humanSizeToBytes(tc.input)
			if tc.errMsg == "" {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				if result != tc.expected {
					t.Errorf("got %v, want %v", result, tc.expected)
				}
			} else {
				if err == nil || !strings.Contains(err.Error(), tc.errMsg) {
					t.Errorf("expected error with '%s', got %v", tc.errMsg, err)
				}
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
			name:     "empty",
			input:    []string{},
			expected: []string{},
		},
		{
			name:     "simple",
			input:    []string{"10M", "1K", "1G"},
			expected: []string{"1K", "10M", "1G"},
		},
		{
			name:     "mixed valid invalid",
			input:    []string{"10M", "invalid", "1K"},
			expected: []string{"1K", "10M", "invalid"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := &Sorter{Rows: append([]string{}, tc.input...)}
			err := s.SortHumanReadableSizes()
			if err != nil {
				t.Errorf("SortHumanReadableSizes() error: %v", err)
			}
			if !reflect.DeepEqual(s.Rows, tc.expected) {
				t.Errorf("got %v, want %v", s.Rows, tc.expected)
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
			name:     "simple",
			rows:     []string{"Jan 2024", "Feb 2024"},
			column:   1,
			expected: []string{"Jan 2024", "Feb 2024"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			sorter := &Sorter{Rows: tt.rows}
			err := sorter.SortByMonth(tt.column)
			if err != nil {
				t.Errorf("SortByMonth() error: %v", err)
			}
			if !reflect.DeepEqual(sorter.Rows, tt.expected) {
				t.Errorf("got %v, want %v", sorter.Rows, tt.expected)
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
			name:     "sorted",
			input:    []string{"apple", "banana"},
			expected: "",
		},
		{
			name:     "unsorted",
			input:    []string{"banana", "apple"},
			expected: "неправильный порядок: apple\n",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := &Sorter{Rows: tc.input}
			res := s.CheckIfSorted()
			if res != tc.expected {
				t.Errorf("got %q, want %q", res, tc.expected)
			}
		})
	}
}
