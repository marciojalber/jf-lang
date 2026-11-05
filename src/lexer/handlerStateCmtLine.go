package lexer

import (
	"strings"
)

func (self *Scanner) initStateCmtLine() {
	self.tick(2)
	ini := self.token.Ini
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
		self.lin++
		self.col = 1
		self.cursor++
		self.token = self.NewToken(0)
		self.shiftState()
		return

	default:
		self.token.Val += string(char)
	}

	self.tick(1)
}
