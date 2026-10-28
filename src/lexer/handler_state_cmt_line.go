package lexer

import (
	"strings"
)

func (self *Scanner) initStateCmtLine() {
	self.tick(2)
	self.token = Token{
		Ini:    self.token.Ini,
		Lin:    self.lin,
		Col:    self.col,
		Kind:   T_CMT_LINE,
		Ignore: true,
	}
}

func (self *Scanner) handleStateCmtLine() {
	char := self.filesSource[self.fileRef].data[self.cursor]

	switch char {

	case 13:
	case 10:
		self.token.Val = strings.TrimSpace(self.token.Val)
		self.addToken()
		self.lin++
		self.col = 1
		self.cursor++
		self.token = Token{}
		self.shiftState()
		return

	default:
		self.token.Val += string(char)
	}

	self.tick(1)
}
