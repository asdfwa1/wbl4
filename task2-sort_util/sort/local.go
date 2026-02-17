package sort

import (
	"sort"
	"sort-util/types"
	"sort-util/utils"
)

func LocalSort(lines []string, opts types.SortingOptions) []string {
	if len(lines) == 0 {
		return lines
	}

	workingLines := make([]string, len(lines))
	copy(workingLines, lines)

	if opts.IgnoreBlanks {
		for i, line := range workingLines {
			workingLines[i] = utils.TrimRightSpaces(line)
		}
	}

	if opts.Unique {
		sort.Slice(workingLines, func(i, j int) bool {
			cmp := utils.CompareValues(workingLines[i], workingLines[j], opts)
			if opts.Reverse {
				return cmp > 0
			}
			return cmp < 0
		})

		return RemoveDuplicatesStable(workingLines)
	}

	sort.Slice(workingLines, func(i, j int) bool {
		cmp := utils.CompareValues(workingLines[i], workingLines[j], opts)
		if opts.Reverse {
			return cmp > 0
		}
		return cmp < 0
	})

	return workingLines
}

func RemoveDuplicatesStable(lines []string) []string {
	if len(lines) == 0 {
		return lines
	}

	result := make([]string, 0, len(lines))
	seen := make(map[string]struct{})

	for _, line := range lines {
		if _, exists := seen[line]; !exists {
			seen[line] = struct{}{}
			result = append(result, line)
		}
	}
	return result
}
