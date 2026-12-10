package main

func getNameCounts(names []string) map[rune]map[string]int {
	result := make(map[rune]map[string]int)
	for _, name := range names {
		if name == "" {
			continue
		}
		first := []rune(name)[0]
		if _, ok := result[first]; !ok {
			result[first] = make(map[string]int)
		}
		result[first][name]++
	}
	return result
}
