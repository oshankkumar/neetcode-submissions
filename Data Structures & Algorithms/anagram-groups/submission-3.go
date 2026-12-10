
type ascciset [26]byte

func groupAnagrams(strs []string) [][]string {
	groups := make(map[ascciset][]string)

	for _, str := range strs {
		var s ascciset
		for _, b := range []byte(str) {
			s[b-'a']++
		}
		groups[s] = append(groups[s], str)
	}

	var result [][]string
	for _, g := range groups {
		result = append(result, g)
	}
	return result
}