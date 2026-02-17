package utils

import (
	"sort-util/types"
	"strconv"
	"strings"
	"time"
)

func CompareValues(a, b string, opts types.SortingOptions) int {
	keyA := getSortKey(a, opts)
	keyB := getSortKey(b, opts)

	if opts.MonthSort {
		monthA := parseMonth(keyA)
		monthB := parseMonth(keyB)
		if monthA == 0 && monthB == 0 {
			if keyA < keyB {
				return -1
			} else if keyA > keyB {
				return 1
			}
			return 0
		} else if monthA == 0 && monthB != 0 {
			return -1
		} else if monthA != 0 && monthB == 0 {
			return 1
		} else {
			if monthA < monthB {
				return -1
			} else if monthA > monthB {
				return 1
			}
			return 0
		}
	}

	if opts.HumanNumeric {
		numA := parseHumanNumber(keyA)
		numB := parseHumanNumber(keyB)
		if numA < numB {
			return -1
		} else if numA > numB {
			return 1
		}
	}

	if opts.Numeric {
		numA, errA := parseFloat(keyA)
		numB, errB := parseFloat(keyB)
		if errA == nil && errB == nil {
			if numA < numB {
				return -1
			} else if numA > numB {
				return 1
			}
			return 0
		} else if errA == nil && errB != nil {
			return -1
		} else if errA != nil && errB == nil {
			return 1
		}
	}

	if keyA < keyB {
		return -1
	} else if keyA > keyB {
		return 1
	}
	return 0
}

func getSortKey(s string, opts types.SortingOptions) string {
	if opts.Column <= 0 {
		if opts.IgnoreBlanks {
			return TrimRightSpaces(s)
		}
		return s
	}

	cols := splitPreservingEmpty(s, opts.Delimiter)

	if opts.Column <= len(cols) {
		key := cols[opts.Column-1]
		if opts.IgnoreBlanks {
			return TrimRightSpaces(key)
		}
		return key
	}

	// Если колонка не существует - возвращаем пустую строку
	// В GNU sort строки с отсутствующей колонкой идут в начале
	return ""
}

func splitPreservingEmpty(s, sep string) []string {
	if sep == "" {
		return strings.Split(s, " ")
	}
	return strings.Split(s, sep)
}

func TrimRightSpaces(s string) string {
	return strings.TrimRight(s, " \t")
}

func parseMonth(str string) time.Month {
	str = strings.ToUpper(strings.TrimSpace(str))
	if len(str) < 3 {
		return 0
	}

	monthAbbr := str[:3]
	months := map[string]time.Month{
		"JAN": time.January, "FEB": time.February, "MAR": time.March,
		"APR": time.April, "MAY": time.May, "JUN": time.June,
		"JUL": time.July, "AUG": time.August, "SEP": time.September,
		"OCT": time.October, "NOV": time.November, "DEC": time.December,
	}

	if month, ok := months[monthAbbr]; ok {
		return month
	}
	return 0
}

func parseHumanNumber(s string) float64 {
	s = strings.ToUpper(strings.TrimSpace(s))
	if s == "" {
		return 0
	}

	multiplier := 1.0
	lastChar := s[len(s)-1]

	switch lastChar {
	case 'K':
		multiplier = 1_000.0
		s = s[:len(s)-1]
	case 'M':
		multiplier = 1_000_000.0
		s = s[:len(s)-1]
	case 'G':
		multiplier = 1_000_000_000.0
		s = s[:len(s)-1]
	case 'T':
		multiplier = 1_000_000_000_000.0
		s = s[:len(s)-1]
	}

	num, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}

	return num * multiplier
}

func parseFloat(s string) (float64, error) {
	return strconv.ParseFloat(strings.TrimSpace(s), 64)
}
