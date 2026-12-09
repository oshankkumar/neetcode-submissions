
import "maps"

type Anagrams struct {
	Words []string
	Freq  map[rune]int
}

func (a Anagrams) Match(str string) bool {
	if len(a.Words) == 0 {
		return false
	}

	frq := make(map[rune]int)
	for _, c := range str {
		if _, ok := a.Freq[c]; !ok {
			return false
		}
		frq[c]++
	}
	return maps.Equal(frq, a.Freq)
}

func (a *Anagrams) Insert(str string) {
	a.Words = append(a.Words, str)
	if len(a.Words) == 1 {
		a.Freq = make(map[rune]int)
		for _, c := range str {
			a.Freq[c]++
		}
	}
}

func groupAnagrams(strs []string) [][]string {
	var aa []*Anagrams

	for _, str := range strs {
		var matched bool
		for _, a := range aa {
			if a.Match(str) {
				matched = true
				a.Insert(str)
				break
			}
		}
		if !matched {
			var a Anagrams
			a.Insert(str)
			aa = append(aa, &a)
		}
	}

	var result [][]string
	for _, a := range aa {
		result = append(result, a.Words)
	}
	return result
}
