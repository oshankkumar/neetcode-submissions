
type Solution struct{}

func (s *Solution) Encode(strs []string) string {
	return string(encode(strs))
}

func (s *Solution) Decode(encoded string) []string {
	return decode([]byte(encoded))
}

func encode(strs []string) []byte {
	var totalLen int
	for _, str := range strs {
		totalLen += 1 + len(str)
	}

	encoded := make([]byte, totalLen)

	var i int
	for _, str := range strs {
		encoded[i] = uint8(len(str))
		i++
		copy(encoded[i:i+len(str)], []byte(str))
		i += len(str)
	}

	return encoded
}

func decode(encoded []byte) []string {
	var dec []string
	var i int
	for i < len(encoded) {
		l := int(encoded[i])
		i++
		dec = append(dec, string(encoded[i:i+l]))
		i += l
	}
	return dec
}
