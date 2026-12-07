func isValid(s string) bool {
   // 1. s is a string composed of a defined set of chars 
   // 2. The chars are () {} []
   // 3. I have to validate if the string is valid using the following rules
   // 4. Every open bracket is closed by the same type of close bracket
   // 5 Open brackets are closed in the correct order, I can't close a parantheses with a ]
   // 6. Every close bracket has a corresponding open bracket of the same type. I can't close if it wasn't opened

	// test case: ([{}])
	// an odd length can never be true
	if len(s) % 2 != 0 {
		return false
	}

	stack := make([]rune, len(s)) // len = 6
	idx := 0 // 0 | 1 | 2 | 3 | 2 | 1
	for _, c := range s { // ( | [ | { | } | ] | )
		if isOpenBracket(c) { // true | true | true | false | false | false
			stack[idx] = c	// [ '(', '[', '{' ]
			idx++
			continue
		}
		if isCloseBracket(c) { // true | true | true
			if idx == 0  { // false | false | false
				// if the stack is empty and it's a closing bracket, the string can't be valid
				return false
			}

			// the last char added isn't the opening bracket
			if oposing(stack[idx-1]) != c { // oposing from '}' = '}' -> true | ']' = ']' -> true | ')' = ')' -> true
				return false
			}
			idx-- // 3-1 = 2 | 1 | 0
		}
		if idx < 0 { // false | false | false
			return false
		}
	}
	if idx != 0 {
		return false
	}
	return true
}

func oposing(c rune) rune {
	switch c {
		case '(':
			return ')'
		case '[':
			return ']'
		case '{':
			return '}'
		case ')':
			return '('
		case ']':
			return '['
		case '}':
			return '{'
		default:
			return 'A'
	}
}

func isOpenBracket(c rune) bool {
	if c == '[' {
		return true
	}
	if c == '(' {
		return true
	}
	if c == '{' {
		return true
	}
	return false
}

func isCloseBracket(c rune) bool {
	if c == ']' {
		return true
	}
	if c == ')' {
		return true
	}
	if c == '}' {
		return true
	}
	return false
}