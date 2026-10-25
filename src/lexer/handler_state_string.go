package lexer

import "fmt"

type HandlerStateString struct {
	linIni, colIni int
	strSign        rune
	strScaping     bool
}

func (self *HandlerStateString) init(scanner *Scanner) {
	self.linIni = scanner.lin
	self.colIni = scanner.col
	scanner.col++
	self.strSign = scanner.filesSource[scanner.fileActive].data[scanner.cursor]
	scanner.token = Token{
		Ini:  scanner.cursor,
		Lin:  scanner.lin,
		Col:  scanner.col,
		Kind: T_VAL_STR,
	}

	scanner.cursor++
}

func (self *HandlerStateString) handle(scanner *Scanner) {
	char := scanner.filesSource[scanner.fileActive].data[scanner.cursor]

	if self.strScaping {
		scanner.token.Val += string(char)
		scanner.tick(1)
		self.strScaping = false
		return
	}

	switch char {

	case '\\':
		self.strScaping = true

	case 13:
	case 10:
		scanner.lin++
		scanner.col = 0
		scanner.token.Val += string(char)

	case self.strSign:
		scanner.tick(1)
		scanner.addToken()
		scanner.shiftState()
		return

	default:
		scanner.token.Val += string(char)
	}

	scanner.tick(1)
}

func (self *HandlerStateString) captureErrors(scanner *Scanner) {
	msg := "String opened at [%d:%d] with [%s] and not closed."
	scanner.errors = append(scanner.errors, TokenErr{
		Lin: scanner.lin,
		Col: scanner.col,
		Msg: fmt.Sprintf(msg, self.linIni, self.colIni, string(self.strSign)),
	})
}
