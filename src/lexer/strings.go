package lexer

func (self *Scanner) CaptureString() {
	self.col++
	self.strSign = self.data[self.cursor]
	self.token = Token{
		Ini:  self.cursor,
		Lin:  self.lin,
		Col:  self.col,
		Kind: T_VAL_STR,
	}

	self.cursor++

	for self.cursor < self.length {
		char := self.data[self.cursor]

		if self.strScaping {
			self.token.Val += string(char)
			self.tick(1)
			self.strScaping = false
			continue
		}

		switch char {

		case '\\':
			self.strScaping = true

		case 13:
		case 10:
			self.lin++
			self.col = 0
			self.token.Val += string(char)

		case self.strSign:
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
