package lexer

import "fmt"

type HandlerStateString struct {
	strLinIni, strColIni int
	strSign              rune
	strScaping           bool
}

func (self *Scanner) initStateString() {
	self.strLinIni = self.lin
	self.strColIni = self.col
	self.col++
	self.strSign = self.filesSource[self.fileRef].data[self.cursor]
	self.token = self.NewToken()
	self.token.Ini = self.cursor
	self.token.Lin = self.lin
	self.token.Col = self.col
	self.token.Kind = T_VAL_STR

	self.cursor++
}

func (self *Scanner) handleStateString() {
	char := self.filesSource[self.fileRef].data[self.cursor]

	if self.strScaping {
		self.token.Val += string(char)
		self.tick(1)
		self.strScaping = false
		return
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
		self.shiftState()
		return

	default:
		self.token.Val += string(char)
	}

	self.tick(1)
}

func (self *Scanner) errorsStateString() {
	msg := "String opened at [%d:%d] with [%s] and not closed."
	msg = fmt.Sprintf(msg, self.strLinIni, self.strColIni, string(self.strSign))
	self.addError(self.lin, self.col, msg)
}
