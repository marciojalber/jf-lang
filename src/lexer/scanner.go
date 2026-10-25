package lexer

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
)

type TokenErr struct {
	Lin int
	Col int
	Msg string
}

type FileSource struct {
	filename string
	data     []rune
	length   int
}

type Scanner struct {
	filesSource []FileSource
	fileActive  int
	filesMap    map[string]int
	cursor      int

	aliases map[string]string

	token Token
	lin   int
	col   int

	eol [2]int
	sep [2]int

	scopeIndexes map[int]rune
	scopePending [][3]int

	hStateStack  []HandlerState
	hStateActive HandlerState
	fileChain    []string
	imports      []string
	waitingFile  bool

	tokens []Token
	errors []TokenErr
}

func NewScanner(fname string, aliases map[string]string) *Scanner {
	fname = strings.ReplaceAll(fname, "\\", "/")
	_data, err := os.ReadFile(fname)
	if err != nil {
		msg := "File [%s] not found."
		log.Fatalf(msg, fname)
	}

	data := []rune(string(_data))
	lin := 1
	col := 1

	return &Scanner{
		filesMap: map[string]int{},
		filesSource: []FileSource{
			{
				filename: fname,
				data:     data,
				length:   len(data),
			},
		},
		aliases: aliases,

		lin: lin,
		col: col,
		eol: [2]int{1, 0},

		scopeIndexes: map[int]rune{},
	}
}

func (self *Scanner) Filename() string {
	return self.filesSource[0].filename
}

func (self *Scanner) Tokens() []Token {
	return self.tokens
}

func (self *Scanner) Scan() bool {
	self.addState(HandlerStateGlobal{})
	self.captureTokens()
	self.captureScopeErrors()
	self.captureHandlerStateErrors()

	fmt.Println(self.fileChain)
	fmt.Println(self.imports)

	self.hStateStack = []HandlerState{}
	if len(self.errors) != 0 {
		return false
	}

	return self.getImports()
}

func (self *Scanner) addState(state HandlerState) {
	self.hStateActive = state
	self.hStateActive.init(self)
	self.hStateStack = append(self.hStateStack, state)
}

func (self *Scanner) shiftState() {
	last_states := len(self.hStateStack) - 1
	self.hStateStack = self.hStateStack[:last_states]
	self.hStateActive = self.hStateStack[last_states-1]
}

func (self *Scanner) captureTokens() {
	for self.cursor < self.filesSource[self.fileActive].length {
		self.hStateActive.handle(self)
	}

	self.addToken()
}

func (self *Scanner) GetKindFromFirstChar() bool {
	char := self.filesSource[self.fileActive].data[self.cursor]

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
		if self.cursor+symbols[i].Length-1 >= self.filesSource[self.fileActive].length {
			continue
		}

		chars := string(self.filesSource[self.fileActive].data[self.cursor : self.cursor+symbols[i].Length])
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
				self.addState(&HandlerStateCmtLine{})
				return true

			case T_SIGN_CMT_MULTILINE:
				self.addState(&HandlerStateCmtMulti{})
				return true

			case T_INI_IMPORT:
				self.addState(&HandlerStateImport{})
				return true

			case T_SIGN_STR1, T_SIGN_STR2, T_SIGN_STR3:
				self.addState(&HandlerStateString{})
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
	char := self.filesSource[self.fileActive].data[self.cursor]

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
			next_char := self.filesSource[self.fileActive].data[self.cursor+1]
			if self.cursor+1 < self.filesSource[self.fileActive].length && next_char >= '0' && next_char <= '9' {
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

	kind := self.token.Kind
	switch kind {

	case T_INI_IMPORT,
		T_OPEN_ATTRIB,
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

	case T_END_IMPORT,
		T_CLOSE_BRACKET,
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

	if self.waitingFile {
		if kind == T_VAL_STR {
			self.tokens[len(self.tokens)-1].Ignore = true
			self.token.Ignore = true
			last_file := filepath.Dir(self.filesSource[self.fileActive].filename) + "/" + self.token.Val + ".4dml"
			last_file, _ = filepath.Abs(last_file)
			self.imports = append(self.imports, last_file)
		} else {
			msg := "Was expected file name instead of"
			self.errors = append(self.errors, TokenErr{
				Lin: self.token.Lin,
				Col: self.token.Col,
				Msg: msg,
			})
		}
	}

	self.token.End = self.cursor
	self.token.Len = len(self.token.Val)
	self.token.ScopeLevel = uint8(len(self.scopePending))
	self.tokens = append(self.tokens, self.token)
	self.token = Token{}
	self.waitingFile = false
	self.eol = [2]int{0, 0}
	self.sep = [2]int{0, 0}

	if kind == T_IMPORT {
		self.waitingFile = true
	}
}

func (self *Scanner) tick(tot int) {
	self.col += tot
	self.cursor += tot
}

func (self *Scanner) captureHandlerStateErrors() {
	for {
		len_hstates := len(self.hStateStack)
		if len_hstates == 0 {
			break
		}
		len_hstates--
		state := self.hStateStack[len_hstates]
		self.hStateStack = self.hStateStack[:len_hstates]
		state.captureErrors(self)
	}
}

func (self *Scanner) getImports() bool {
	return true
}
