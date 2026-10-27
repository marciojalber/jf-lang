package lexer

import "fmt"

type HandlerStateImport struct {
	linIni, colIni int
	importSign     rune
}

func (self *Scanner) initStateImport() {
	self.linIni = self.lin
	self.colIni = self.col
	len_kind := len(T_END_IMPORT.Pattern())
	self.col += len_kind
	self.importSign = self.filesSource[self.fileRef].data[self.cursor]
	self.token = Token{
		Ini:    self.cursor,
		Lin:    self.lin,
		Col:    self.col,
		Kind:   T_IMPORT,
		Ignore: true,
	}

	self.cursor += len_kind
}

func (self *Scanner) handleStateImport() {
	lenght := self.filesSource[self.fileRef].length
	if self.cursor+1 >= lenght {
		if self.token.Kind != T_INVALID {
			self.token.Kind = T_INVALID
			self.token.Col -= len(T_END_IMPORT.Pattern())
		}
	}

	char := self.filesSource[self.fileRef].data[self.cursor]
	chars := self.filesSource[self.fileRef].data[self.cursor : self.cursor+2]

	if string(chars) == T_END_IMPORT.Pattern() {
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
	self.errors = append(self.errors, TokenErr{
		Lin: self.lin,
		Col: self.col,
		Msg: fmt.Sprintf(msg, self.linIni, self.colIni, string(self.importSign)),
	})
}
