
type Solution struct{}

func (s *Solution) Encode(strs []string) string {
	return string(encode(strs))
}

func (s *Solution) Decode(encoded string) []string {
	return decode([]byte(encoded))
}

func encode(strs []string) []byte {
	var buf bytes.Buffer

	for _, str := range strs {
		buf.WriteByte('#')
		buf.WriteByte(uint8(len(str)))
		buf.WriteString(str)
	}

	return buf.Bytes()
}

func decode(b []byte) []string {
	buf := bytes.NewBuffer(b)

	var strs []string
	for buf.Len() > 0 {
		b, _ := buf.ReadByte()
		var l uint8
		if b == '#' {
			l, _ = buf.ReadByte()
		}
		str := buf.Next(int(l))
		strs = append(strs, string(str))
	}
	return strs
}
