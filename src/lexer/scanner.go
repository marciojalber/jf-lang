package lexer

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type TokenErr struct {
	Lin     int
	Col     int
	Msg     string
	FileIdx int
}

type FileImport struct {
	filename string
	lin, col int
}

type FileSource struct {
	filename string
	data     []rune
	length   int
	imports  []FileImport
	tokens   []Token
}

type FileReplace struct {
	pos       int
	fsource   string
	fimported string
}

type FileTrack struct {
	fileIdx  int
	lin, col int
}

type Scanner struct {
	filename string
	aliases  map[string]string
	cursor   int
	parsed   bool
	tokens   []Token

	fileTrack     []FileTrack
	filesSource   []FileSource
	filesMap      map[string]int
	replaces      []FileReplace
	replacesCount map[string]int
	fileRef       int

	token Token
	lin   int
	col   int

	eol [2]int
	sep [2]int

	scopeIndexes map[int]rune
	scopePending [][3]int

	HandlerState
	HandlerStateImport
	HandlerStateString
	HandlerStateCmtMulti

	errors []TokenErr
}

func NewScanner(fname string, aliases map[string]string) *Scanner {
	fname, _ = filepath.Abs(fname)
	scanner := &Scanner{
		filename:      fname,
		filesMap:      map[string]int{},
		replacesCount: map[string]int{},
		aliases:       aliases,
	}

	return scanner
}

func (self *Scanner) Filename() string {
	return self.filename
}

func (self *Scanner) Tokens() []Token {
	return self.tokens
}

func (self *Scanner) Scan() bool {
	self.scanFile(self.filename)
	if len(self.errors) != 0 {
		return false
	}

	cur := len(self.replaces)
	ftokens := make([][]Token, len(self.filesSource))
	ftokens[0] = self.filesSource[0].tokens

	for ; cur > 0; cur-- {
		replace := self.replaces[cur-1]

		idx_source := self.filesMap[replace.fsource]
		if len(ftokens[idx_source]) == 0 {
			ftokens[idx_source] = self.filesSource[idx_source].tokens
		}

		idx_imported := self.filesMap[replace.fimported]
		if len(ftokens[idx_imported]) == 0 {
			ftokens[idx_imported] = self.filesSource[idx_imported].tokens
		}

		ftokens[idx_source] = slices.Concat(
			ftokens[idx_source][:replace.pos],
			ftokens[idx_imported],
			ftokens[idx_source][replace.pos:],
		)

		self.replacesCount[replace.fimported]--
		if self.replacesCount[replace.fimported] == 0 {
			delete(self.replacesCount, replace.fimported)
		}
	}
	self.tokens = ftokens[0]

	return true
}

func (self *Scanner) scanFile(fname string) {
	// Gets the absolute path
	fname, err := filepath.Abs(fname)
	if err != nil {
		msg := "Filename [%s] invalid."
		log.Fatalf(msg, fname)
	}

	for i, fTrack := range self.fileTrack {
		if self.filesSource[fTrack.fileIdx].filename != fname {
			continue
		}

		msg := make([]string, 0, len(self.fileTrack)-i+2)
		msg = append(msg, "Circular reference:")
		for _, ft := range self.fileTrack[i:] {
			pos := fmt.Sprintf(" [%d:%d]", ft.lin, ft.col)
			msg = append(msg, self.filesSource[ft.fileIdx].filename+pos)
		}
		msg = append(msg, "-> "+fname)
		log.Fatal(strings.Join(msg, "\n"))
	}

	// Gets the file content
	_data, err := os.ReadFile(fname)
	if err != nil {
		msg := "File [%s] not found or unaccessible."
		log.Fatalf(msg, fname)
	}
	data := []rune(string(_data))

	// Adds the file to the parsed files
	len_files := len(self.filesSource)
	self.filesMap[fname] = len_files
	self.filesSource = append(self.filesSource, FileSource{
		filename: fname,
		data:     data,
		length:   len(data),
	})

	// Track files and gets the active reference
	len_track := len(self.fileTrack)
	self.fileTrack = append(self.fileTrack, FileTrack{
		fileIdx: self.filesMap[fname],
	})
	self.fileRef = len_track

	// Init parser
	self.cursor = 0
	self.lin = 1
	self.col = 1
	self.eol = [2]int{1, 0}
	self.scopeIndexes = map[int]rune{}

	self.addState(StateGlobal)
	self.captureTokens()
	self.captureScopeErrors()
	self.captureHandlerStateErrors()

	self.hStateStack = []State{}

	for _, fImport := range self.filesSource[self.fileRef].imports {
		self.fileTrack[len_track].lin = fImport.lin
		self.fileTrack[len_track].col = fImport.col
		self.scanFile(fImport.filename)
	}

	self.fileTrack = self.fileTrack[:len_track]
}

func (self *Scanner) captureTokens() {
	for self.cursor < self.filesSource[self.fileRef].length {
		switch self.hStateActive {

		case StateGlobal:
			self.handleStateGlobal()

		case StateCmtLine:
			self.handleStateCmtLine()

		case StateCmtMulti:
			self.handleStateCmtMulti()

		case StateImport:
			self.handleStateImport()

		case StateString:
			self.handleStateString()
		}
	}

	self.addToken()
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
				self.initStateCmLine()
				self.addState(StateCmtLine)
				return true

			case T_SIGN_CMT_MULTILINE:
				self.addState(StateCmtMulti)
				return true

			case T_INI_IMPORT:
				self.initStateImport()
				self.addState(StateImport)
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

func (self *Scanner) addToken() {
	if self.token.Kind == 0 {
		return
	}

	if self.token.Kind == T_INVALID {
		self.errors = append(self.errors, TokenErr{
			Lin:     self.token.Lin,
			Col:     self.token.Col,
			Msg:     "Token invalid.",
			FileIdx: self.filesMap[self.filesSource[self.fileRef].filename],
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
			len(self.filesSource[self.fileRef].tokens),
			int(kind),
			int(kind.GetScopeCloser()),
		})
		self.scopeIndexes[len(self.filesSource[self.fileRef].tokens)] = '+'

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
			self.scopeIndexes[len(self.filesSource[self.fileRef].tokens)] = '-'
		} else {
			msg := "Closer `%s` unexpected. To close `%s`, opened at [%d:%d], was expected `%s`."
			token := self.filesSource[self.fileRef].tokens[last_pending[0]]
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

	if kind == T_IMPORT {
		fImport := filepath.Dir(self.filesSource[self.fileRef].filename)
		fImport += "/" + self.token.Val + ".4dml"
		fImport, _ = filepath.Abs(fImport)
		self.replaces = append(self.replaces, FileReplace{
			pos:       len(self.filesSource[self.fileRef].tokens),
			fsource:   self.filesSource[self.fileRef].filename,
			fimported: fImport,
		})
		if _, ok := self.replacesCount[fImport]; !ok {
			self.replacesCount[fImport] = 0
		}
		self.replacesCount[fImport]++

		add_import := true
		for _, file := range self.filesSource[self.fileRef].imports {
			if fImport == file.filename {
				add_import = false
				break
			}
		}

		if add_import {
			self.filesSource[self.fileRef].imports = append(self.filesSource[self.fileRef].imports, FileImport{
				filename: fImport,
				lin:      self.token.Lin,
				col:      self.token.Col,
			})
		}
	}

	self.token.End = self.cursor
	self.token.Len = len(self.token.Val)
	self.token.ScopeLevel = uint8(len(self.scopePending))
	self.filesSource[self.fileRef].tokens = append(self.filesSource[self.fileRef].tokens, self.token)
	self.token = Token{}
	self.eol = [2]int{0, 0}
	self.sep = [2]int{0, 0}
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
		switch state {

		case StateCmtMulti:
			self.errorsStateCmtMulti()

		case StateImport:
			self.errorsStateImport()

		case StateString:
			self.errorsStateString()
		}
	}
}
