package lexer

import (
	"fmt"
	"strings"
)

func (self *TokenHandler) CaptureLineComment() {
	self.tick(2)
	self.token = Token{
		Ini:    self.token.Ini,
		Lin:    self.lin,
		Col:    self.col,
		Kind:   T_CMT_LINE,
		Ignore: true,
	}

	for self.cursor < self.length {
		char := self.data[self.cursor]

		switch char {

		case 13:
		case 10:
			self.token.Val = strings.TrimSpace(self.token.Val)
			self.addToken()
			self.lin++
			self.col = 1
			self.cursor++
			self.token = Token{}
			return

		default:
			self.token.Val += string(char)
		}

		self.tick(1)
	}
}

func (self *TokenHandler) CaptureMultilineComment() {
	self.multiCmt = append(self.multiCmt, [2]int{self.lin, self.col})
	self.tick(2)
	self.token = Token{
		Ini:    self.token.Ini,
		Lin:    self.lin,
		Col:    self.col,
		Kind:   T_CMT_MULTILINE,
		Ignore: true,
	}

	for self.cursor < self.length {
		char := self.data[self.cursor]

		switch char {

		case 13:
		case 10:
			self.lin++
			self.col = 0

		case '/':
			if self.cursor+1 < self.length && self.data[self.cursor+1] == '*' {
				self.multiCmt = append(self.multiCmt, [2]int{self.lin, self.col})
			}

		case '*':
			if self.cursor+1 < self.length && self.data[self.cursor+1] == '/' {
				tot_cmt_stack := len(self.multiCmt) - 1
				self.multiCmt = self.multiCmt[:tot_cmt_stack]
				if tot_cmt_stack == 0 {
					self.tick(2)
					self.addToken()
					return
				}
			}

		default:
			self.token.Val += string(char)
		}

		self.tick(1)
	}
}

func (self *TokenHandler) captureCommentErrors() {
	if len(self.multiCmt) != 0 {
		for _, item := range self.multiCmt {
			msg := "Multiline comment opened at [%d:%d] and not closed."
			self.errors = append(self.errors, TokenErr{
				Lin: self.lin,
				Col: self.col,
				Msg: fmt.Sprintf(msg, item[0], item[1]),
			})
		}
	}
}
