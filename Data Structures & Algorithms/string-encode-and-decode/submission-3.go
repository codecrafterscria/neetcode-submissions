type Solution struct{}

func (s *Solution) Encode(strs []string) string {
	res := ""
	for _, str := range strs {
		res += strconv.Itoa(len(str))
		res += "#"
		res += str
	}
	return res
}

func (s *Solution) Decode(encoded string) []string {
	if len(encoded) == 0 {
		return []string{}
	}
	res := []string{}

	offset := 0
	readLength := true
	str := []rune{}

	r := []rune(encoded)

	// encoded = 5#Hello5#World
	for i := 0; i < len(encoded); i++ {
		char := r[i]

		if char == '#' && readLength {
			readLength = false
			l, _ := strconv.Atoi(string(str))
			if l == 0 {
				offset++
				res = append(res, "")
				readLength = true
				continue
			}
			str = []rune{}
			offset += l
			continue
		}

		str = append(str, char)

		if offset == i && !readLength {
			res = append(res, string(str))
			readLength = true	
			str = []rune{}
			offset++
			continue
		}


		if readLength {
			offset++
			continue
		}
	}

	return res
}
