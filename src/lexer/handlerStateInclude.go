package lexer

import "fmt"

type HandlerStateInclude struct {
	linIni, colIni int
	includeSign    rune
}

func (self *Scanner) initStateInclude() {
	self.linIni = self.lin
	self.colIni = self.col
	len_kind := len(T_END_INCLUDE.Pattern())
	self.col += len_kind
	self.includeSign = self.filesSource[self.fileRef].data[self.cursor]
	self.token = self.NewToken(T_INCLUDE)
	self.token.Ignore = true
	self.cursor += len_kind

	if self.filesMap != nil {
		return
	}

	self.addError(
		self.lin,
		self.col,
		"Parsing code directly dont't accept includes.",
	)
}

func (self *Scanner) handleStateInclude() {
	lenght := self.filesSource[self.fileRef].length
	if self.cursor+1 >= lenght {
		if self.token.Kind != T_INVALID {
			self.token.Kind = T_INVALID
			self.token.Col -= len(T_END_INCLUDE.Pattern())
		}
	}

	char := self.filesSource[self.fileRef].data[self.cursor]
	chars := self.filesSource[self.fileRef].data[self.cursor : self.cursor+2]

	if string(chars) == T_END_INCLUDE.Pattern() {
		self.addInclude()
		self.tick(2)
		self.addToken()
		self.shiftState()
		return
	}

	switch char {

	case 13:
	case 10:
		self.lin++
		self.col = 0
		self.token.Val += string(char)

	default:
		self.token.Val += string(char)
	}

	self.tick(1)
}

func (self *Scanner) errorsStateImport() {
	msg := "String opened at [%d:%d] with [%s] and not closed."
	msg = fmt.Sprintf(msg, self.linIni, self.colIni, string(self.includeSign))
	self.addError(self.lin, self.col, msg)
}
