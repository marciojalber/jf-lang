package lexer

import (
	"fmt"
	"log"
	"strings"
)

type TokenErr struct {
	Lin int
	Col int
	Msg string
}

type Scanner struct {
	evaluated bool
	filename  string
	aliases   map[string]string
	cursor    int
	parsed    bool
	_tokens   []Token
	tokens    []Token

	token Token
	lin   int
	col   int

	eol [2]int
	sep [2]int

	HandlerInclude

	HandlerState
	HandlerStateInclude
	HandlerStateString
	HandlerStateCmtMulti

	hasErrors bool
}

func (self *Scanner) Filename() string {
	if self.filename == "" {
		return "<code>"
	}

	return self.filename
}

func (self *Scanner) Length() int {
	return len(self.tokens)
}

func (self *Scanner) GetToken(pos int) Token {
	return self.tokens[pos]
}

func (self *Scanner) Tokens() []Token {
	return self.tokens
}

func (self *Scanner) Files() (res []string) {
	for _, file := range self.filesSource {
		res = append(res, file.filename)
	}

	return res
}

func NewScanner(fname, code string, aliases map[string]string) *Scanner {
	scanner := &Scanner{
		aliases: aliases,
	}

	if fname != "" {
		scanner.filesMap = map[string]int{}
		scanner.filename = fname
		scanner.addFileSource(scanner.filename, false)
		return scanner
	}

	data_txt := []rune(string(code))
	scanner.filesSource = append(scanner.filesSource, FileSource{
		filename: "<code>",
		data:     data_txt,
		length:   len(data_txt),
	})
	return scanner
}

func (self *Scanner) Scan() bool {
	if self.evaluated {
		return self.hasErrors
	}

	self.evaluated = true

	self.scanFile(0)
	self.execReplaces()

	if self.hasErrors {
		return false
	}

	return true
}

func (self *Scanner) scanFile(fIdx int) {
	// Gets the absolute path
	for i, fTrack := range self.fileTrack {
		if fTrack.fileIdx != fIdx {
			continue
		}

		msg := make([]string, 0, len(self.fileTrack)-i+2)
		msg = append(msg, "Circular reference:")
		for _, ft := range self.fileTrack[i:] {
			pos := fmt.Sprintf(" [%d:%d]", ft.lin, ft.col)
			msg = append(msg, self.filesSource[ft.fileIdx].filename+pos)
		}
		msg = append(msg, "-> "+self.filesSource[fIdx].filename)
		log.Fatal(strings.Join(msg, "\n"))
	}

	// Track files and gets the active reference
	len_track := len(self.fileTrack)
	self.fileTrack = append(self.fileTrack, FileTrack{
		fileIdx: fIdx,
	})
	self.fileRef = fIdx
	self.filesSource[self.fileRef].scopeIndexes = map[int]rune{}

	// Init parser
	self.cursor = 0
	self.lin = 1
	self.col = 1
	self.eol = [2]int{1, 0}

	self.addState(StateGlobal)
	self.captureTokens()
	self.captureScopeErrors()
	self.captureHandlerStateErrors()

	self.hStateStack = []State{}

	for _, fInclude := range self.filesSource[self.fileRef].includes {
		self.fileTrack[len_track].lin = fInclude.lin
		self.fileTrack[len_track].col = fInclude.col
		self.scanFile(fInclude.fileIdx)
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

		case StateInclude:
			self.handleStateInclude()

		case StateString:
			self.handleStateString()
		}
	}

	self.addToken()
}

func (self *Scanner) addToken() {
	if self.token.Kind == 0 {
		return
	}

	if self.token.Kind == T_INVALID {
		self.addError(self.token.Lin, self.token.Col, "Token invalid.")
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

	case T_INI_MODESQL,
		T_INI_INCLUDE,
		T_OPEN_ATTRIB,
		T_OPEN_BRACKET,
		T_OPEN_ARGS,
		T_OPEN_PAREN,
		T_OPEN_CURLY,
		T_DO:

		self.scopeOpen(kind)

	case T_END_INCLUDE,
		T_CLOSE_BRACKET,
		T_CLOSE_PAREN,
		T_CLOSE_CURLY,
		T_END:

		self.scopeClose(kind)

	case T_SIGN_CMTMULT_CLOSE:
		self.addError(self.token.Lin, self.token.Col, "Closing multiline without previous opening.")

	case T_COMP_CONST:
		self.token.Val = self.GetConstVal(self.token)
	}

	self.token.End = self.cursor
	self.token.Len = len(self.token.Val)
	self.token.ScopeLevel = uint8(len(self.filesSource[self.fileRef].scopePending))

	lastTkIdx := len(self._tokens)
	self._tokens = append(self._tokens, self.token)
	self.filesSource[self.fileRef].tokens = append(self.filesSource[self.fileRef].tokens, lastTkIdx)

	self.token = self.NewToken(0)
	self.eol = [2]int{0, 0}
	self.sep = [2]int{0, 0}
}

func (self *Scanner) NewToken(kind TokenKind) Token {
	return Token{
		FileIdx: self.fileRef,
		Lang:    self.filesSource[self.fileRef].lang,
		Kind:    kind,
		Ini:     self.cursor,
		Lin:     self.lin,
		Col:     self.col,
	}
}

func (self *Scanner) tick(tot int) {
	self.col += tot
	self.cursor += tot
}

func (self *Scanner) addError(lin, col int, msg string) {
	self.hasErrors = true
	self.filesSource[self.fileRef].errors = append(self.filesSource[self.fileRef].errors, TokenErr{
		Lin: lin,
		Col: col,
		Msg: msg,
	})
}
