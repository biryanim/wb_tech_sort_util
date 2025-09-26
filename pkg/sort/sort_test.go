package sort

import (
	"reflect"
	"strings"
	"testing"
)

func TestGetColumn(t *testing.T) {
	tests := []struct {
		line     string
		Column   int
		expected string
	}{
		{"apple\tbanana\tcherry", 1, "apple"},
		{"apple\tbanana\tcherry", 2, "banana"},
		{"apple\tbanana\tcherry", 3, "cherry"},
		{"apple\tbanana\tcherry", 4, ""},
		{"apple\tbanana\tcherry", 0, "apple\tbanana\tcherry"},
	}

	for _, test := range tests {
		result := GetColumn(test.line, test.Column)
		if result != test.expected {
			t.Errorf("GetColumn(%q, %d) = %q, expected %q",
				test.line, test.Column, result, test.expected)
		}
	}
}

func TestParseHumanSize(t *testing.T) {
	tests := []struct {
		input    string
		expected float64
		hasError bool
	}{
		{"1024", 1024, false},
		{"1K", 1024, false},
		{"1M", 1024 * 1024, false},
		{"1.5K", 1536, false},
		{"2GB", 2 * 1024 * 1024 * 1024, false},
		{"invalid", 0, true},
	}

	for _, test := range tests {
		result, err := ParseHumanSize(test.input)
		if test.hasError {
			if err == nil {
				t.Errorf("ParseHumanSize(%q) should return error", test.input)
			}
		} else {
			if err != nil {
				t.Errorf("ParseHumanSize(%q) returned unexpected error: %v", test.input, err)
			}
			if result != test.expected {
				t.Errorf("ParseHumanSize(%q) = %f, expected %f", test.input, result, test.expected)
			}
		}
	}
}

func TestCleanLineFromTrailingBlanks(t *testing.T) {
	tests := []struct {
		input       string
		ignoreBlank bool
		expected    string
	}{
		{"hello   ", true, "hello"},
		{"hello   ", false, "hello   "},
		{"hello\t\t", true, "hello"},
		{"hello", true, "hello"},
		{"hello", false, "hello"},
	}

	for _, test := range tests {
		result := CleanLineFromTrailingBlanks(test.input, test.ignoreBlank)
		if result != test.expected {
			t.Errorf("CleanLineFromTrailingBlanks(%q, %v) = %q, expected %q",
				test.input, test.ignoreBlank, result, test.expected)
		}
	}
}

func TestSorter(t *testing.T) {
	tests := []struct {
		name     string
		lines    []string
		options  Options
		expected []string
	}{
		{
			name:     "basic string sort",
			lines:    []string{"cherry", "apple", "banana"},
			options:  Options{},
			expected: []string{"apple", "banana", "cherry"},
		},
		{
			name:     "Reverse string sort",
			lines:    []string{"apple", "banana", "cherry"},
			options:  Options{Reverse: true},
			expected: []string{"cherry", "banana", "apple"},
		},
		{
			name:     "NumericSort sort",
			lines:    []string{"10", "2", "20", "1"},
			options:  Options{NumericSort: true},
			expected: []string{"1", "2", "10", "20"},
		},
		{
			name:     "NumericSort Reverse sort",
			lines:    []string{"1", "2", "10", "20"},
			options:  Options{NumericSort: true, Reverse: true},
			expected: []string{"20", "10", "2", "1"},
		},
		{
			name:     "Column sort",
			lines:    []string{"b\t2", "a\t3", "c\t1"},
			options:  Options{Column: 2, NumericSort: true},
			expected: []string{"c\t1", "b\t2", "a\t3"},
		},
		{
			name:     "MonthSort sort",
			lines:    []string{"Dec", "Jan", "Mar", "Feb"},
			options:  Options{MonthSort: true},
			expected: []string{"Jan", "Feb", "Mar", "Dec"},
		},
		{
			name:     "HumanNumericSort readable sort",
			lines:    []string{"1M", "1K", "1G", "100"},
			options:  Options{HumanNumericSort: true},
			expected: []string{"100", "1K", "1M", "1G"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			sortable := Sorter{Lines: test.lines, Options: test.options}

			// Создаем копию для сортировки
			lines := make([]string, len(test.lines))
			copy(lines, test.lines)
			sortable.Lines = lines

			// Сортируем
			for i := 0; i < len(lines); i++ {
				for j := i + 1; j < len(lines); j++ {
					sortable.Lines = lines
					if sortable.Less(j, i) {
						lines[i], lines[j] = lines[j], lines[i]
					}
				}
			}

			if !reflect.DeepEqual(lines, test.expected) {
				t.Errorf("Sort failed for %s.\nGot:      %v\nExpected: %v",
					test.name, lines, test.expected)
			}
		})
	}
}

func TestRemoveDuplicates(t *testing.T) {
	tests := []struct {
		input    []string
		expected []string
	}{
		{
			input:    []string{"a", "a", "b", "c", "c", "c"},
			expected: []string{"a", "b", "c"},
		},
		{
			input:    []string{"a", "b", "c"},
			expected: []string{"a", "b", "c"},
		},
		{
			input:    []string{},
			expected: []string{},
		},
		{
			input:    []string{"a"},
			expected: []string{"a"},
		},
	}

	for _, test := range tests {
		result := RemoveDuplicates(test.input)
		if !reflect.DeepEqual(result, test.expected) {
			t.Errorf("RemoveDuplicates(%v) = %v, expected %v",
				test.input, result, test.expected)
		}
	}
}

func TestCheckSorted(t *testing.T) {
	tests := []struct {
		name     string
		lines    []string
		options  Options
		expected bool
	}{
		{
			name:     "sorted strings",
			lines:    []string{"apple", "banana", "cherry"},
			options:  Options{},
			expected: true,
		},
		{
			name:     "unsorted strings",
			lines:    []string{"cherry", "apple", "banana"},
			options:  Options{},
			expected: false,
		},
		{
			name:     "sorted numbers",
			lines:    []string{"1", "2", "10", "20"},
			options:  Options{NumericSort: true},
			expected: true,
		},
		{
			name:     "unsorted numbers (string sort)",
			lines:    []string{"1", "10", "2", "20"},
			options:  Options{NumericSort: true},
			expected: false,
		},
		{
			name:     "Reverse sorted",
			lines:    []string{"cherry", "banana", "apple"},
			options:  Options{Reverse: true},
			expected: true,
		},
		{
			name:     "empty slice",
			lines:    []string{},
			options:  Options{},
			expected: true,
		},
		{
			name:     "single element",
			lines:    []string{"apple"},
			options:  Options{},
			expected: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := CheckSorted(test.lines, test.options)
			if result != test.expected {
				t.Errorf("CheckSorted for %s: got %v, expected %v",
					test.name, result, test.expected)
			}
		})
	}
}

func TestReadLines(t *testing.T) {
	input := "line1\nline2\nline3\n"
	reader := strings.NewReader(input)

	lines, err := ReadLines(reader)
	if err != nil {
		t.Fatalf("ReadLines failed: %v", err)
	}

	expected := []string{"line1", "line2", "line3"}
	if !reflect.DeepEqual(lines, expected) {
		t.Errorf("ReadLines() = %v, expected %v", lines, expected)
	}
}
