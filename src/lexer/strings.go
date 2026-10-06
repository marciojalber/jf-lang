package lexer

func (self *TokenHandler) CaptureString() {
	self.col++
	self.token = Token{
		Lin:  self.lin,
		Col:  self.col,
		Kind: T_STR,
	}

	self.cursor++

	for self.cursor < self.length {
		char := self.data[self.cursor]

		switch char {

		case 13:
		case 10:
			self.lin++
			self.col = 0

		case []rune(T_SIGN_STR.Pattern())[0]:
			if self.token.Val != "" {
				self.tokens = append(self.tokens, self.token)
			}

			self.col++
			self.token = Token{}

			self.cursor++
			return

		default:
			self.token.Val += string(char)
		}

		self.col++
		self.cursor++
	}
}
