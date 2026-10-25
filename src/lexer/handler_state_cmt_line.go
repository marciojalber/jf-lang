package lexer

import (
	"strings"
)

type HandlerStateCmtLine struct{}

func (HandlerStateCmtLine) init(scanner *Scanner) {
	scanner.tick(2)
	scanner.token = Token{
		Ini:    scanner.token.Ini,
		Lin:    scanner.lin,
		Col:    scanner.col,
		Kind:   T_CMT_LINE,
		Ignore: true,
	}
}

func (HandlerStateCmtLine) handle(scanner *Scanner) {
	char := scanner.filesSource[scanner.fileActive].data[scanner.cursor]

	switch char {

	case 13:
	case 10:
		scanner.token.Val = strings.TrimSpace(scanner.token.Val)
		scanner.addToken()
		scanner.lin++
		scanner.col = 1
		scanner.cursor++
		scanner.token = Token{}
		scanner.shiftState()
		return

	default:
		scanner.token.Val += string(char)
	}

	scanner.tick(1)
}

func (self *HandlerStateCmtLine) captureErrors(scanner *Scanner) {}
