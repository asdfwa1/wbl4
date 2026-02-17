package utils

func SplitLines(lines []string, n int) [][]string {
	if n <= 0 {
		n = 1
	}
	if len(lines) == 0 {
		chunks := make([][]string, n)
		for i := range chunks {
			chunks[i] = []string{}
		}
		return chunks
	}

	chunkSize := (len(lines) + n - 1) / n
	var shards [][]string

	for i := 0; i < len(lines); i += chunkSize {
		end := i + chunkSize
		if end > len(lines) {
			end = len(lines)
		}
		shards = append(shards, lines[i:end])
	}

	for len(shards) < n {
		shards = append(shards, []string{})
	}

	return shards[:n]
}
