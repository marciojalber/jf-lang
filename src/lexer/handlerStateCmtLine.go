package lexer

import (
	"strings"
)

func (self *Scanner) initStateCmtLine() {
	ini := self.token.Ini
	self.tick(2)
	self.token = self.NewToken(T_CMT_LINE)
	self.token.Ignore = true
	self.token.Ini = ini
}

func (self *Scanner) handleStateCmtLine() {
	char := self.filesSource[self.fileRef].data[self.cursor]

	switch char {

	case 13:
	case 10:
		self.token.Val = strings.TrimSpace(self.token.Val)
		self.addToken()
		self.shiftState()
		return

	default:
		self.token.Val += string(char)
	}

	self.tick(1)
}
