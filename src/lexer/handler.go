package lexer

import (
	"log"
	"os"
)

type TokenHandler struct {
	cursor int
	data   []rune
	length int
	token  Token
	lin    uint32
	col    uint32

	tokens []Token
}

func NewTokenHandler(fname string) *TokenHandler {
	_data, err := os.ReadFile(fname)
	if err != nil {
		msg := "File [%s] not found."
		log.Fatalf(msg, fname)
	}

	data := []rune(string(_data))
	return &TokenHandler{
		data:   data,
		length: len(data),
		lin:    1,
		col:    1,
	}
}

func (self *TokenHandler) CaptureTokens() {
	self.token = NewToken(self.lin, 1, 0)

	for self.cursor < self.length {
		char := self.data[self.cursor]
		switch char {

		case '#':
			self.addToken()
			self.CaptureComment()
			continue

		case '"':
			self.addToken()
			self.CaptureString()
			continue

		case ' ':
			self.addToken()
			self.advancePos()
			self.token = NewToken(self.lin, self.col, 0)

			continue

		case 10:
			self.addToken()

			self.lin++
			self.col = 1
			self.token = NewToken(self.lin, self.col, 0)

			self.cursor++
			continue

		case 13:

		default:
			if len(self.token.Val) == 0 {
				self.SetKindFromFirstChar(char)
			} else {
				self.SetKindFromSequentialChar(char)
			}
			self.token.Val += string(char)
		}

		self.advancePos()
	}

	self.addToken()
}

func (self *TokenHandler) addToken() {
	if self.token.Val != "" {
		self.token.Kind = GetKeywordKind(self.token)
		self.tokens = append(self.tokens, self.token)
	}
}

func (self *TokenHandler) advancePos() {
	self.col++
	self.cursor++
}

func (self *TokenHandler) SetKindFromFirstChar(char rune) {
}

func (self *TokenHandler) SetKindFromSequentialChar(char rune) {
}

func (self *TokenHandler) IdentifyTokens() {
	/*
		for _, t := range self.tokens {
			for _,
			}
	*/
}

func (self *TokenHandler) Tokens() []Token {
	return self.tokens
}
