package lexer

import (
	"bytes"
	"log"
	"os"
)

type TokenHandler struct {
	cursor uint32
	data   []byte
	length uint32
	token  Token
	lin    uint32
	col    uint32

	tokens []Token
}

func NewTokenHandler(fname string) TokenHandler {

	data, err := os.ReadFile(fname)
	if err != nil {
		msg := "File [%s] not found."
		log.Fatalf(msg, fname)
	}

	return TokenHandler{
		data:   data,
		length: uint32(len(data)),
		lin:    1,
		col:    1,
	}
}

func (self *TokenHandler) CaptureTokens() {
	self.token = NewToken(self.lin, 1, 0)

	for self.cursor < self.length {
		char := self.data[self.cursor]
		switch char {

		case 13:
			self.col++
			self.cursor++

		case 10:
			if !bytes.Equal([]byte{}, self.token.Val) {
				self.token.Kind = GetKeywordKind(self.token)
				self.tokens = append(self.tokens, self.token)
			}

			self.lin++
			self.col = 1
			self.token = NewToken(self.lin, self.col, 0)

			self.cursor++
			continue

		case '#':
			if !bytes.Equal([]byte{}, self.token.Val) {
				self.token.Kind = GetKeywordKind(self.token)
				self.tokens = append(self.tokens, self.token)
			}

			self.CaptureComment()
			continue

		case '"':
			if !bytes.Equal([]byte{}, self.token.Val) {
				self.token.Kind = GetKeywordKind(self.token)
				self.tokens = append(self.tokens, self.token)
			}

			self.CaptureString()
			continue

		case ' ':
			if !bytes.Equal([]byte{}, self.token.Val) {
				self.token.Kind = GetKeywordKind(self.token)
				self.tokens = append(self.tokens, self.token)
			}

			self.col++
			self.token = NewToken(self.lin, self.col, 0)

			self.cursor++
			continue

		default:
			self.token.Val = append(self.token.Val, char)
			self.col++
			self.cursor++
		}
	}

	if !bytes.Equal([]byte{}, self.token.Val) {
		self.token.Kind = GetKeywordKind(self.token)
		self.tokens = append(self.tokens, self.token)
	}
}

func (self *TokenHandler) CaptureString() {
	self.col++
	self.token = NewToken(self.lin, self.col, T_String)

	self.cursor++

	for self.cursor < self.length {
		char := self.data[self.cursor]

		switch char {

		case 13:
		case 10:
			self.lin++
			self.col = 0

		case '"':
			if !bytes.Equal([]byte{}, self.token.Val) {
				self.tokens = append(self.tokens, self.token)
			}

			self.col++
			self.token = NewToken(self.lin, self.col, 0)

			self.cursor++
			return

		default:
			self.token.Val = append(self.token.Val, char)
		}

		self.col++
		self.cursor++
	}
}

func (self *TokenHandler) CaptureComment() {
	self.col++
	self.token = NewToken(self.lin, self.col, T_Comment)

	self.cursor++

	for self.cursor < self.length {
		char := self.data[self.cursor]

		switch char {

		case 13:
		case 10:
			if !bytes.Equal([]byte{}, self.token.Val) {
				self.token.Val = bytes.TrimSpace(self.token.Val)
				self.tokens = append(self.tokens, self.token)
			}

			self.lin++
			self.token = NewToken(self.lin, self.col, 0)

			self.col = 1
			return

		default:
			self.token.Val = append(self.token.Val, char)
		}

		self.col++
		self.cursor++
	}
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
