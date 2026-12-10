import "slices"

func groupAnagrams(strs []string) [][]string {
	groups := make(map[string][]string)

	for _, str := range strs {
		s := []rune(str)
		slices.Sort(s)

		groups[string(s)] = append(groups[string(s)], str)
	}

	var result [][]string
	for _, g := range groups {
		result = append(result, g)
	}
	return result
}
