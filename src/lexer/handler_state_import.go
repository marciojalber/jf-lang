package lexer

import "fmt"

type HandlerStateImport struct {
	linIni, colIni int
	strSign        rune
	strScaping     bool
}

func (self *HandlerStateImport) init(scanner *Scanner) {
	self.linIni = scanner.lin
	self.colIni = scanner.col
	len_kind := len(T_END_IMPORT.Pattern())
	scanner.col += len_kind
	self.strSign = scanner.filesSource[scanner.fileActive].data[scanner.cursor]
	scanner.token = Token{
		Ini:    scanner.cursor,
		Lin:    scanner.lin,
		Col:    scanner.col,
		Kind:   T_IMPORT,
		Ignore: true,
	}

	scanner.cursor += len_kind
}

func (self *HandlerStateImport) handle(scanner *Scanner) {
	lenght := scanner.filesSource[scanner.fileActive].length
	if scanner.cursor+1 >= lenght {
		if scanner.token.Kind != T_INVALID {
			scanner.token.Kind = T_INVALID
			scanner.token.Col -= len(T_END_IMPORT.Pattern())
		}
	}

	char := scanner.filesSource[scanner.fileActive].data[scanner.cursor]
	chars := scanner.filesSource[scanner.fileActive].data[scanner.cursor : scanner.cursor+2]

	if string(chars) == T_END_IMPORT.Pattern() {
		scanner.tick(2)
		scanner.addToken()
		scanner.shiftState()
		return
	}

	switch char {

	case 13:
	case 10:
		scanner.lin++
		scanner.col = 0
		scanner.token.Val += string(char)

	default:
		scanner.token.Val += string(char)
	}

	scanner.tick(1)
}

func (self *HandlerStateImport) captureErrors(scanner *Scanner) {
	msg := "String opened at [%d:%d] with [%s] and not closed."
	scanner.errors = append(scanner.errors, TokenErr{
		Lin: scanner.lin,
		Col: scanner.col,
		Msg: fmt.Sprintf(msg, self.linIni, self.colIni, string(self.strSign)),
	})
}
