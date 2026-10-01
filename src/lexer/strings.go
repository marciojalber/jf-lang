package lexer

func (self *TokenHandler) CaptureString() {
	self.col++
	self.token = NewToken(self.lin, self.col, T_String)

	self.cursor++

	for self.cursor < self.length {
		char := self.data[self.cursor]

		switch char {

		case 13:
		case 10:
			self.lin++
			self.col = 0

		case '"':
			if self.token.Val != "" {
				self.tokens = append(self.tokens, self.token)
			}

			self.col++
			self.token = NewToken(self.lin, self.col, 0)

			self.cursor++
			return

		default:
			self.token.Val += string(char)
		}

		self.col++
		self.cursor++
	}
}
