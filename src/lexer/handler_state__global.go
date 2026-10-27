package lexer

import "fmt"

func (self *Scanner) handleStateGlobal() {
	char := self.filesSource[self.fileRef].data[self.cursor]

	switch char {

	case '\r', ' ':
		self.addToken()
		self.tick(1)

	case ',':
		if self.eol[0] != 0 {
			msg := "Separator unexpected. End of line found at [%d:%d]"
			self.errors = append(self.errors, TokenErr{
				Lin: self.lin,
				Col: self.col,
				Msg: fmt.Sprintf(msg, self.eol[0], self.eol[1]),
			})
			self.addToken()
			self.tick(1)
			return
		}

		if self.token.Kind != T_NONE {
			self.addToken()
		} else if self.sep[0] != 0 {
			msg := "One separator was already used at [%d:%d]"
			self.errors = append(self.errors, TokenErr{
				Lin: self.lin,
				Col: self.col,
				Msg: fmt.Sprintf(msg, self.sep[0], self.sep[1]),
			})
			self.addToken()
			self.tick(1)
			return
		}

		lin := self.lin
		col := self.col
		self.token = Token{
			Ini:  self.cursor,
			Lin:  self.lin,
			Col:  self.col,
			Kind: T_SEP,
		}
		self.tick(1)
		self.addToken()

		self.sep = [2]int{lin, col}
		return

	case '\n':
		self.addToken()

		if self.sep[0] != 0 {
			msg := "After separator was expected something at [%d:%d]"
			self.errors = append(self.errors, TokenErr{
				Lin: self.lin,
				Col: self.col,
				Msg: fmt.Sprintf(msg, self.sep[0], self.sep[1]),
			})
		}

		if self.eol[0] == 0 {
			self.token = Token{
				Ini:  self.cursor,
				Lin:  self.lin,
				Col:  self.col,
				Kind: T_EOL,
			}
			self.cursor++
			self.addToken()
			self.eol = [2]int{self.lin, self.col}
		} else {
			self.cursor++
		}

		self.lin++
		self.col = 1
		return

	default:
		if self.token.Kind == 0 {
			self.token = Token{
				Lin: self.lin,
				Col: self.col,
				Ini: self.cursor,
			}

			if self.GetKindFromFirstChar() {
				return
			}

			if self.CaptureSymbol() {
				return
			}

			self.token.Kind = T_INVALID
			self.token.Val += string(char)
			self.tick(1)
			return
		}

		if self.GetKindFromSequentialChar() {
			self.tick(1)
			return
		}

		if self.CaptureSymbol() {
			return
		}

		self.token.Kind = T_INVALID
		self.token.Val += string(self.filesSource[self.fileRef].data[self.cursor])
		self.tick(1)
	}
}
