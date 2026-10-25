package lexer

import (
	"fmt"
)

type HandlerStateCmtMulti struct {
	multiCmt [][2]int
}

func (self *HandlerStateCmtMulti) init(scanner *Scanner) {
	self.multiCmt = append(self.multiCmt, [2]int{scanner.lin, scanner.col})
	scanner.tick(2)
	scanner.token = Token{
		Ini:    scanner.token.Ini,
		Lin:    scanner.lin,
		Col:    scanner.col,
		Kind:   T_CMT_MULTILINE,
		Ignore: true,
	}
}

func (self *HandlerStateCmtMulti) handle(scanner *Scanner) {
	char := scanner.filesSource[scanner.fileActive].data[scanner.cursor]

	switch char {

	case 13:
	case 10:
		scanner.lin++
		scanner.col = 0

	case '/':
		if scanner.cursor+1 < scanner.filesSource[scanner.fileActive].length && scanner.filesSource[scanner.fileActive].data[scanner.cursor+1] == '*' {
			self.multiCmt = append(self.multiCmt, [2]int{scanner.lin, scanner.col})
		}

	case '*':
		if scanner.cursor+1 < scanner.filesSource[scanner.fileActive].length && scanner.filesSource[scanner.fileActive].data[scanner.cursor+1] == '/' {
			tot_cmt_stack := len(self.multiCmt) - 1
			self.multiCmt = self.multiCmt[:tot_cmt_stack]
			if tot_cmt_stack == 0 {
				scanner.tick(2)
				scanner.addToken()
				scanner.shiftState()
				return
			}
		}

	default:
		scanner.token.Val += string(char)
	}

	scanner.tick(1)
}

func (self *HandlerStateCmtMulti) captureErrors(scanner *Scanner) {
	if len(self.multiCmt) != 0 {
		for _, item := range self.multiCmt {
			msg := "Multiline comment opened at [%d:%d] and not closed."
			scanner.errors = append(scanner.errors, TokenErr{
				Lin: scanner.lin,
				Col: scanner.col,
				Msg: fmt.Sprintf(msg, item[0], item[1]),
			})
		}
	}
}
