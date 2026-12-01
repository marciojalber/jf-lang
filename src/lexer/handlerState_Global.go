package lexer

import (
	"fmt"
)

func (self *Scanner) handleStateGlobal() {
	char := self.filesSource[self.fileRef].data[self.cursor]

	switch char {

	case '\r', ' ':
		self.addToken()
		self.tick(1)

	case ',':
		if self.token.Kind != T_NONE {
			self.addToken()
		}

		if self.eol[0] != 0 {
			msg := "Separator unexpected. End of line found at [%d:%d]"
			msg = fmt.Sprintf(msg, self.eol[0], self.eol[1])
			self.addError(self.lin, self.col, msg)
			self.addToken()
		}

		if self.sep[0] != 0 {
			msg := "One separator was already used at [%d:%d]"
			msg = fmt.Sprintf(msg, self.sep[0], self.sep[1])
			self.addError(self.lin, self.col, msg)
		}

		self.addToken()
		lin := self.lin
		col := self.col
		self.token = self.NewToken(T_SEP)
		self.token.Val = string(char)
		self.tick(1)
		self.addToken()

		self.sep = [2]int{lin, col}
		return

	case '\n':
		self.addToken()

		if self.eol[0] == 0 {
			self.token = self.NewToken(T_EOL)
			self.token.Val = "\n"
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
			self.token = self.NewToken(0)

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

	case T_IDENT, T_COMP_CONST, T_PARAM:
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

			case T_SIGN_LABEL:
				tokens := self.filesSource[self.fileRef].tokens
				len_tokens := len(tokens)
				if len_tokens != 0 {
					idx_tk := tokens[len_tokens-1]
					tk := self._tokens[idx_tk]
					if tk.Kind == T_IDENT && tk.Lin == self.lin && tk.Col+tk.Len == self.col {
						self._tokens[idx_tk].Kind = T_LABEL
						self._tokens[idx_tk].End++
						self._tokens[idx_tk].Len++
						self.tick(symbols[i].Length)
						return true
					}
				}

				next_char := self.getNextChar()
				if next_char == '_' || (next_char|32) >= 'a' && (next_char|32) <= 'z' {
					self.token.Kind = T_PARAM
					self.tick(symbols[i].Length)
					return true
				}

			case T_OPEN_PAREN:
				tokens := self.filesSource[self.fileRef].tokens
				len_tokens := len(tokens)
				if len_tokens != 0 {
					tk := self._tokens[tokens[len_tokens-1]]
					if tk.Kind == T_IDENT && tk.Lin == self.lin && tk.Col+tk.Len == self.col {
						kind = T_OPEN_ARGS
					}
				}

			case T_SIGN_COMP_CONST:
				self.token.Kind = T_COMP_CONST
				self.tick(symbols[i].Length)
				return true

			case T_CMT_LINE_SQL:
				if self.filesSource[self.fileRef].lang == LangSQL {
					self.initStateCmtLine()
					self.addState(StateCmtLine)
					return true
				}

			case T_SIGN_CMT_LINE:
				if self.filesSource[self.fileRef].lang != LangSQL {
					self.initStateCmtLine()
					self.addState(StateCmtLine)
					return true
				}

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

			case T_MINUS:
				if self.useMinusForNegativeNumber() {
					return true
				}
			}

			self.token = self.NewToken(kind)
			self.token.Val = tptrn.Pattern()

			self.tick(symbols[i].Length)
			self.addToken()
			return true
		}
	}

	return false
}

func (self *Scanner) useMinusForNegativeNumber() bool {
	// Check whether the next char is a number
	next_char := self.getNextChar()
	if next_char < '0' || next_char > '9' {
		return false
	}

	// Check whether the previous char is number, var
	// or closes some composed value, precedence or func call
	tokens := self.filesSource[self.fileRef].tokens
	active_tk := len(tokens)
	for {
		if active_tk == 0 {
			break
		}
		active_tk--

		tk := self._tokens[tokens[active_tk]]
		if tk.Ignore {
			continue
		}

		switch tk.Kind {
		case T_CLOSE_BRACKET,
			T_CLOSE_CURLY,
			T_CLOSE_PAREN,
			T_VAL_NIL,
			T_VAL_STR,
			T_VAL_BOOL,
			T_VAL_INT,
			T_VAL_FLOAT,
			T_VAL_LIST,
			T_VAL_LIST_BOOL,
			T_VAL_LIST_STR,
			T_VAL_LIST_INT,
			T_VAL_LIST_FLOAT,
			T_VAL_MAP:
			return false
		}
	}

	self.token = self.NewToken(T_VAL_INT)
	self.token.Val = "-"
	self.tick(1)
	return true
}

func (self *Scanner) getNextChar() rune {
	next_pos := self.cursor + 1
	if next_pos >= self.filesSource[self.fileRef].length {
		return 0
	}

	return self.filesSource[self.fileRef].data[next_pos]
}
