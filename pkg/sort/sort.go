package sort

import (
	"bufio"
	"io"
	"regexp"
	"strconv"
	"strings"
)

// Options parameters for sort
type Options struct {
	Column              int
	NumericSort         bool
	Reverse             bool
	Unique              bool
	MonthSort           bool
	IgnoreLeadingBlanks bool
	CheckSorted         bool
	HumanNumericSort    bool
}

var monthOrder = map[string]int{
	"Jan": 1, "Feb": 2, "Mar": 3, "Apr": 4, "May": 5, "Jun": 6,
	"Jul": 7, "Aug": 8, "Sep": 9, "Oct": 10, "Nov": 11, "Dec": 12,
}

// ReadLines read lines from reader
func ReadLines(reader io.Reader) ([]string, error) {
	var lines []string
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	return lines, scanner.Err()
}

// GetColumn get column from line
func GetColumn(line string, column int) string {
	if column == 0 {
		return line
	}

	fields := strings.Split(line, "\t")
	if column > len(fields) {
		return ""
	}
	return fields[column-1]
}

// CleanLineFromTrailingBlanks remove trailing blanks from line
func CleanLineFromTrailingBlanks(line string, ignoreBlank bool) string {
	if ignoreBlank {
		return strings.TrimRight(line, " \t ")
	}
	return line
}

var humanSizeRegex = regexp.MustCompile(`^(\d+(?:\.\d+)?)\s*([KMGTPE]?)B?$`)

// ParseHumanSize convert human size into bytes
func ParseHumanSize(s string) (float64, error) {
	s = strings.TrimSpace(strings.ToUpper(s))
	matches := humanSizeRegex.FindStringSubmatch(s)
	if matches == nil {
		return strconv.ParseFloat(s, 64)
	}

	num, err := strconv.ParseFloat(matches[1], 64)
	if err != nil {
		return 0, err
	}

	suffix := matches[2]
	multipliers := map[string]float64{
		"":  1,
		"K": 1024,
		"M": 1024 * 1024,
		"G": 1024 * 1024 * 1024,
		"T": 1024 * 1024 * 1024 * 1024,
		"P": 1024 * 1024 * 1024 * 1024 * 1024,
		"E": 1024 * 1024 * 1024 * 1024 * 1024 * 1024,
	}

	return num * multipliers[suffix], nil
}

// Sorter lines with sort parameters
type Sorter struct {
	Lines   []string
	Options Options
}

func (s *Sorter) Len() int {
	return len(s.Lines)
}
func (s *Sorter) Swap(i, j int) {
	s.Lines[i], s.Lines[j] = s.Lines[j], s.Lines[i]
}

func (s *Sorter) Less(i, j int) bool {
	line1 := s.Lines[i]
	line2 := s.Lines[j]

	val1 := GetColumn(line1, s.Options.Column)
	val2 := GetColumn(line2, s.Options.Column)

	val1 = CleanLineFromTrailingBlanks(val1, s.Options.IgnoreLeadingBlanks)
	val2 = CleanLineFromTrailingBlanks(val2, s.Options.IgnoreLeadingBlanks)

	var result bool
	switch {
	case s.Options.HumanNumericSort:
		num1, err1 := ParseHumanSize(val1)
		num2, err2 := ParseHumanSize(val2)
		if err1 != nil && err2 != nil {
			result = val1 < val2
		} else if err1 != nil {
			result = true
		} else if err2 != nil {
			result = false
		} else {
			result = num1 < num2
		}
	case s.Options.NumericSort:
		num1, err1 := strconv.ParseFloat(val1, 64)
		num2, err2 := strconv.ParseFloat(val2, 64)
		if err1 != nil && err2 != nil {
			result = val1 < val2
		} else if err1 != nil {
			result = true
		} else if err2 != nil {
			result = false
		} else {
			result = num1 < num2
		}

	case s.Options.MonthSort:
		month1, ok1 := monthOrder[val1]
		month2, ok2 := monthOrder[val2]
		if !ok1 && !ok2 {
			result = val1 < val2
		} else if !ok1 {
			result = false
		} else if !ok2 {
			result = true
		} else {
			result = month1 < month2
		}
	default:
		result = val1 < val2
	}

	if s.Options.Reverse {
		result = !result
	}
	return result
}

// RemoveDuplicates remove duplicates from lines
func RemoveDuplicates(lines []string) []string {
	if len(lines) == 0 {
		return lines
	}

	result := []string{lines[0]}
	for i := 1; i < len(lines); i++ {
		if lines[i] != lines[i-1] {
			result = append(result, lines[i])
		}
	}

	return result
}

// CheckSorted check if lines sorted
func CheckSorted(lines []string, options Options) bool {
	if len(lines) <= 1 {
		return true
	}

	sortable := Sorter{
		Lines:   lines,
		Options: options,
	}

	for i := 1; i < len(lines); i++ {
		if sortable.Less(i, i-1) {
			return false
		}
	}

	return true
}
