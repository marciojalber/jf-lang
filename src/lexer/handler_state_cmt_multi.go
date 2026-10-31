package lexer

import (
	"fmt"
)

type HandlerStateCmtMulti struct {
	multiCmt [][2]int
}

func (self *Scanner) initStateCmtMulti() {
	self.multiCmt = append(self.multiCmt, [2]int{self.lin, self.col})
	self.tick(2)
	ini := self.token.Ini
	self.token = self.NewToken()
	self.token.Ini = ini
	self.token.Lin = self.lin
	self.token.Col = self.col
	self.token.Kind = T_CMT_MULTILINE
	self.token.Ignore = true
}

func (self *Scanner) handleStateCmtMulti() {
	char := self.filesSource[self.fileRef].data[self.cursor]

	switch char {

	case 13:
	case 10:
		self.lin++
		self.col = 0

	case '/':
		if self.cursor+1 < self.filesSource[self.fileRef].length && self.filesSource[self.fileRef].data[self.cursor+1] == '*' {
			self.multiCmt = append(self.multiCmt, [2]int{self.lin, self.col})
		}

	case '*':
		if self.cursor+1 < self.filesSource[self.fileRef].length && self.filesSource[self.fileRef].data[self.cursor+1] == '/' {
			tot_cmt_stack := len(self.multiCmt) - 1
			self.multiCmt = self.multiCmt[:tot_cmt_stack]
			if tot_cmt_stack == 0 {
				self.tick(2)
				self.addToken()
				self.shiftState()
				return
			}
		}

	default:
		self.token.Val += string(char)
	}

	self.tick(1)
}

func (self *Scanner) errorsStateCmtMulti() {
	if len(self.multiCmt) != 0 {
		for _, item := range self.multiCmt {
			msg := "Multiline comment opened at [%d:%d] and not closed."
			self.filesSource[self.fileRef].errors = append(self.filesSource[self.fileRef].errors, TokenErr{
				Lin: self.lin,
				Col: self.col,
				Msg: fmt.Sprintf(msg, item[0], item[1]),
			})
		}
	}
}
