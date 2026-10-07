package lexer

import (
	"strings"
)

func (self *TokenHandler) CaptureComment() {
	self.tick(2)
	self.token = Token{
		Ini:    self.token.Ini,
		Lin:    self.lin,
		Col:    self.col,
		Kind:   T_CMT_LINE,
		Ignore: true,
	}

	for self.cursor < self.length {
		char := self.data[self.cursor]

		switch char {

		case 13:
		case 10:
			self.token.Val = strings.TrimSpace(self.token.Val)
			self.addToken()
			self.lin++
			self.col = 1
			self.cursor++
			self.token = Token{}
			return

		default:
			self.token.Val += string(char)
		}

		self.tick(1)
	}
}
