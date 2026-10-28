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

func (self *Scanner) GetKindFromFirstChar() bool {
	char := self.filesSource[self.fileRef].data[self.cursor]

	if (char|32) >= 'a' && (char|32) <= 'z' || char == '_' {
		self.token.Kind = T_IDENT
	} else if char >= '0' && char <= '9' {
		self.token.Kind = T_VAL_INT
	}

	if self.token.Kind != T_NONE {
		self.token.Val += string(char)
		self.tick(1)
		return true
	}

	return false
}

func (self *Scanner) GetKindFromSequentialChar() bool {
	char := self.filesSource[self.fileRef].data[self.cursor]

	switch self.token.Kind {

	case T_IDENT, T_COMP_CONST:
		if char == '_' || (char|32) >= 'a' && (char|32) <= 'z' {
			self.token.Val += string(char)
			return true
		}

		if (char) >= '0' && char <= '9' {
			self.token.Val += string(char)
			return true
		}

	case T_VAL_INT:
		if char == '.' {
			next_char := self.filesSource[self.fileRef].data[self.cursor+1]
			if self.cursor+1 < self.filesSource[self.fileRef].length && next_char >= '0' && next_char <= '9' {
				self.token.Kind = T_VAL_FLOAT
				self.token.Val += string(char)
				return true
			}
		}

		if char == '_' {
			return true
		}

		if char >= '0' && char <= '9' {
			self.token.Val += string(char)
			return true
		}

	case T_VAL_FLOAT:
		if char == '_' {
			return true
		}

		if char >= '0' && char <= '9' {
			self.token.Val += string(char)
			return true
		}
	}

	return false
}

func (self *Scanner) CaptureSymbol() bool {
	for i := range symbols {
		if self.cursor+symbols[i].Length-1 >= self.filesSource[self.fileRef].length {
			continue
		}

		chars := string(self.filesSource[self.fileRef].data[self.cursor : self.cursor+symbols[i].Length])
		for _, tptrn := range symbols[i].Patterns {
			if chars != tptrn.Pattern() {
				continue
			}

			self.addToken()
			self.token.Ini = self.cursor
			kind := tptrn

			switch kind {

			case T_OPEN_PAREN:
				len_tokens := len(self.filesSource[self.fileRef].tokens)
				if len_tokens != 0 {
					tk := self.filesSource[self.fileRef].tokens[len_tokens-1]
					if tk.Kind == T_IDENT && tk.Lin == self.lin && tk.Col+tk.Len == self.col {
						kind = T_OPEN_ARGS
					}
				}

			case T_SIGN_COMP_CONST:
				self.token.Kind = T_COMP_CONST
				self.tick(symbols[i].Length)
				return true

			case T_SIGN_CMT_LINE:
				self.initStateCmtLine()
				self.addState(StateCmtLine)
				return true

			case T_SIGN_CMT_MULTILINE:
				self.initStateCmtMulti()
				self.addState(StateCmtMulti)
				return true

			case T_INI_INCLUDE:
				self.initStateInclude()
				self.addState(StateInclude)
				return true

			case T_SIGN_STR1, T_SIGN_STR2, T_SIGN_STR3:
				self.initStateString()
				self.addState(StateString)
				return true
			}

			self.token = Token{
				Ini:  self.cursor,
				Lin:  self.lin,
				Col:  self.col,
				Kind: kind,
				Val:  tptrn.Pattern(),
			}

			self.tick(symbols[i].Length)
			self.addToken()
			return true
		}
	}

	return false
}
