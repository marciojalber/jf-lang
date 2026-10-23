package lexer

import (
	"fmt"
	"log"
	"os"
)

type TokenErr struct {
	Lin int
	Col int
	Msg string
}

type Scanner struct {
	filename string
	data     []rune
	length   int
	cursor   int
	aliases  map[string]string

	token Token
	lin   int
	col   int

	eol      [2]int
	sep      [2]int
	multiCmt [][2]int

	strSign    rune
	strScaping bool

	scopeIndexes map[int]rune
	scopePending [][3]int

	StmtOrder uint16

	tokens []Token
	errors []TokenErr
}

func NewScanner(fname string, aliases map[string]string) *Scanner {
	_data, err := os.ReadFile(fname)
	if err != nil {
		msg := "File [%s] not found."
		log.Fatalf(msg, fname)
	}

	data := []rune(string(_data))
	lin := 1
	col := 1

	return &Scanner{
		filename: fname,
		data:     data,
		length:   len(data),
		aliases:  aliases,

		lin: lin,
		col: col,
		eol: [2]int{1, 0},

		scopeIndexes: map[int]rune{},
	}
}

func (self *Scanner) Filename() string {
	return self.filename
}

func (self *Scanner) Tokens() []Token {
	return self.tokens
}

func (self *Scanner) Scan() bool {
	self.captureTokens()
	self.captureScopeErrors()
	self.captureCommentErrors()
	return len(self.errors) == 0
}

func (self *Scanner) captureTokens() {
	for self.cursor < self.length {
		char := self.data[self.cursor]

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
				continue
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
				continue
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
			self.StmtOrder++

			self.sep = [2]int{lin, col}
			continue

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
				self.StmtOrder++
			} else {
				self.cursor++
			}

			self.lin++
			self.col = 1
			continue

		default:
			if self.token.Kind == 0 {
				self.token = Token{
					Lin: self.lin,
					Col: self.col,
					Ini: self.cursor,
				}

				if self.GetKindFromFirstChar() {
					continue
				}

				if self.CaptureSymbol() {
					continue
				}

				self.token.Kind = T_INVALID
				self.token.Val += string(char)
				self.tick(1)
				continue
			}

			if self.GetKindFromSequentialChar() {
				self.tick(1)
				continue
			}

			if self.CaptureSymbol() {
				continue
			}

			self.token.Kind = T_INVALID
			self.token.Val += string(self.data[self.cursor])
			self.tick(1)
		}
	}

	self.addToken()
}

func (self *Scanner) GetKindFromFirstChar() bool {
	char := self.data[self.cursor]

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

func (self *Scanner) CaptureSymbol() bool {
	for i := range symbols {
		if self.cursor+symbols[i].Length-1 >= self.length {
			continue
		}

		chars := string(self.data[self.cursor : self.cursor+symbols[i].Length])
		for _, tptrn := range symbols[i].Patterns {
			if chars != tptrn.Pattern() {
				continue
			}

			self.addToken()
			self.token.Ini = self.cursor
			kind := tptrn

			switch kind {

			case T_OPEN_PAREN:
				len_tokens := len(self.tokens)
				if len_tokens != 0 {
					tk := self.tokens[len_tokens-1]
					if tk.Kind == T_IDENT && tk.Lin == self.lin && tk.Col+tk.Len == self.col {
						kind = T_OPEN_ARGS
					}
				}

			case T_SIGN_COMP_CONST:
				self.token.Kind = T_COMP_CONST
				self.tick(symbols[i].Length)
				return true

			case T_SIGN_CMT_LINE:
				self.CaptureLineComment()
				return true

			case T_SIGN_CMT_MULTILINE:
				self.CaptureMultilineComment()
				return true

			case T_SIGN_STR1, T_SIGN_STR2, T_SIGN_STR3:
				self.CaptureString()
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

func (self *Scanner) GetKindFromSequentialChar() bool {
	char := self.data[self.cursor]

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
			next_char := self.data[self.cursor+1]
			if self.cursor+1 < self.length && next_char >= '0' && next_char <= '9' {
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

func (self *Scanner) addToken() {
	if self.token.Kind == 0 {
		return
	}

	if self.token.Kind == T_INVALID {
		self.errors = append(self.errors, TokenErr{
			Lin: self.token.Lin,
			Col: self.token.Col,
			Msg: "Token invalid.",
		})
	}

	// CAPTURE THE KEYWORDS
	if self.token.Kind == T_IDENT {
		if newVal, ok := self.aliases[self.token.Val]; ok {
			self.token.Val = newVal
		}
		self.token.Kind = self.token.Kind.GetKeywordKind(self.token.Val)
	}

	switch kind := self.token.Kind; kind {

	case T_OPEN_ATTRIB,
		T_OPEN_BRACKET,
		T_OPEN_ARGS,
		T_OPEN_PAREN,
		T_OPEN_CURLY,
		T_DO:

		self.scopePending = append(self.scopePending, [3]int{
			len(self.tokens),
			int(kind),
			int(kind.GetScopeCloser()),
		})
		self.scopeIndexes[len(self.tokens)] = '+'

	case T_CLOSE_BRACKET,
		T_CLOSE_PAREN,
		T_CLOSE_CURLY,
		T_END:

		if self.sep[0] != 0 {
			msg := "Expected some value after `%s`."
			self.errors = append(self.errors, TokenErr{
				Lin: self.sep[0],
				Col: self.sep[1],
				Msg: fmt.Sprintf(msg, T_SEP.Pattern()),
			})
		}

		len_pending := len(self.scopePending)

		if len_pending == 0 {
			msg := "No scope opened to close with `%s`."
			self.errors = append(self.errors, TokenErr{
				Lin: self.token.Lin,
				Col: self.token.Col,
				Msg: fmt.Sprintf(msg, self.token.Val),
			})
			break
		}

		last_pending := self.scopePending[len_pending-1]
		opener := TokenKind(last_pending[1]).Pattern()
		closer := TokenKind(last_pending[2])

		if closer == kind {
			self.scopePending = self.scopePending[:len_pending-1]
			self.scopeIndexes[len(self.tokens)] = '-'
		} else {
			msg := "Closer `%s` unexpected. To close `%s`, opened at [%d:%d], was expected `%s`."
			token := self.tokens[last_pending[0]]
			self.errors = append(self.errors, TokenErr{
				Lin: self.token.Lin,
				Col: self.token.Col,
				Msg: fmt.Sprintf(msg, self.token.Val, opener, token.Lin, token.Col, closer.Pattern()),
			})
		}

	case T_SIGN_CMTMULT_CLOSE:
		self.errors = append(self.errors, TokenErr{
			Lin: self.token.Lin,
			Col: self.token.Col,
			Msg: "Closing multiline without previous opening.",
		})

	case T_COMP_CONST:
		self.token.Val = self.GetConstVal(self.token)
	}

	self.token.End = self.cursor
	self.token.Len = len(self.token.Val)
	self.token.ScopeLevel = uint8(len(self.scopePending))
	self.token.StmtOrder = self.StmtOrder
	self.tokens = append(self.tokens, self.token)
	self.token = Token{}
	self.eol = [2]int{0, 0}
	self.sep = [2]int{0, 0}
}

func (self *Scanner) tick(tot int) {
	self.col += tot
	self.cursor += tot
}
