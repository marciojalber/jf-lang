package lexer

import "strings"

func (self *TokenHandler) CaptureComment() {
	self.col++
	self.token = NewToken(self.lin, self.col, T_Comment)

	self.cursor++

	for self.cursor < self.length {
		char := self.data[self.cursor]

		switch char {

		case 13:
		case 10:
			self.token.Val = strings.TrimSpace(self.token.Val)
			self.tokens = append(self.tokens, self.token)
			self.lin++
			self.token = NewToken(self.lin, self.col, 0)

			self.col = 1
			return

		default:
			self.token.Val += string(char)
		}

		self.col++
		self.cursor++
	}
}
