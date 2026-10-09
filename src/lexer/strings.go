package lexer

func (self *TokenHandler) CaptureString() {
	self.col++
	self.token = Token{
		Ini:  self.cursor,
		Lin:  self.lin,
		Col:  self.col,
		Kind: T_VAL_STR,
	}

	self.cursor++

	for self.cursor < self.length {
		char := self.data[self.cursor]

		switch char {

		case 13:
		case 10:
			self.lin++
			self.col = 0
			self.token.Val += string(char)

		case []rune(T_SIGN_STR.Pattern())[0]:
			self.tick(1)
			self.addToken()
			self.token = Token{}
			return

		default:
			self.token.Val += string(char)
		}

		self.tick(1)
	}
}
