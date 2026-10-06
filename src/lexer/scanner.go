package lexer

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

type TokenHandler struct {
	cursor int
	data   []rune
	length int

	token Token
	lin   int
	col   int

	scopeIndexes map[int]rune

	tokens []Token
}

func NewScanner(fname string) *TokenHandler {
	_data, err := os.ReadFile(fname)
	if err != nil {
		msg := "File [%s] not found."
		log.Fatalf(msg, fname)
	}

	data := []rune(string(_data))
	lin := 1
	col := 1
	return &TokenHandler{
		data:         data,
		length:       len(data),
		lin:          lin,
		col:          col,
		scopeIndexes: map[int]rune{},
	}
}

func (self *TokenHandler) tick(tot int) {
	self.col += tot
	self.cursor += tot
}

func (self *TokenHandler) CaptureTokens() {
	for self.cursor < self.length {
		char := self.data[self.cursor]

		switch char {

		case '\r', ' ':
			self.addToken()
			self.tick(1)

		case '\n':
			self.addToken()
			self.lin++
			self.col = 1
			self.cursor++
			continue

		default:
			if self.token.Kind == 0 {
				self.token = Token{
					Lin: self.lin,
					Col: self.col,
				}

				if self.CaptureSymbol() {
					continue
				}

				self.SetKindFromFirstChar()
				continue
			}

			if self.CaptureSymbol() {
				continue
			}

			self.token.Val += string(char)
			self.tick(1)
		}
	}

	self.addToken()
}

func (self *TokenHandler) addToken() {
	if self.token.Kind == 0 {
		return
	}

	self.token.Kind = GetKeywordKind(self.token)
	self.tokens = append(self.tokens, self.token)
	self.token = Token{}
}

func (self *TokenHandler) CaptureSymbol() bool {
	for i := range symbols {
		if self.cursor+symbols[i].Length-1 >= self.length {
			continue
		}

		chars := string(self.data[self.cursor : self.cursor+symbols[i].Length])
		for _, tptrn := range symbols[i].Patterns {
			if chars != tptrn.Pattern {
				continue
			}

			self.addToken()

			switch tptrn.Kind {

			case T_OPEN_ATTRIB,
				T_OPEN_BRACKET,
				T_OPEN_PAREN,
				T_OPEN_CURLY:
				self.scopeIndexes[len(self.tokens)] = '+'

			case T_CLOSE_BRACKET,
				T_CLOSE_PAREN,
				T_CLOSE_CURLY:
				self.scopeIndexes[len(self.tokens)] = '-'

			case T_SIGN_CMT_LINE:
				self.CaptureComment()
				return true

			case T_SIGN_STR:
				self.CaptureString()
				return true
			}

			self.token = Token{
				Lin:  self.lin,
				Col:  self.col,
				Kind: tptrn.Kind,
				Val:  tptrn.Pattern,
			}
			self.addToken()
			self.tick(symbols[i].Length)
			return true
		}
	}

	return false
}

func (self *TokenHandler) SetKindFromFirstChar() {
	char := string(self.data[self.cursor])
	self.token.Kind = T_IDENT
	self.token.Val += char
	self.tick(1)
}

/*
func (self *TokenHandler) SetKindFromSequentialChar(char rune) {
}
*/

func (self *TokenHandler) Tokens() []Token {
	return self.tokens
}

const (
	CPink   = "\033[38;5;218m"
	CRed    = "\033[38;2;255;50;0m"
	COrange = "\033[38;2;255;200;0m"
	CBlue   = "\033[94m"
	CGreen  = "\033[92m"
	CGrey   = "\033[38;2;75;75;75m"
	CNormal = "\033[0m"

	SBold  = "\033[1m"
	SUnder = "\033[4m"
)

func (self *TokenHandler) DebuTokens() {
	fmt.Println("  LIN:COL   IGN TOKEN           SCOPE CONTENT")
	fmt.Println("---------------------------------------------")
	for i, t := range self.tokens {
		clr1 := ""
		clr2 := ""
		clr3 := ""
		lin := strconv.Itoa(t.Lin)
		lin = ("     " + lin)[len(lin):]
		col := strconv.Itoa(t.Col)
		col = (col + "     ")[:5]
		ign := "   "
		if t.Ignore {
			ign = "Yes"
			clr1 = CGrey
			clr3 = CNormal
		}
		tname := (t.Kind.Name() + "               ")[:15]
		scope := "     "
		if val, ok := self.scopeIndexes[i]; ok {
			scope = "  " + string(val) + "  "

			if val == '+' {
				clr1 = CGreen
			} else {
				clr1 = COrange
			}
			clr3 = CNormal
		}
		val := strings.ReplaceAll(string(t.Val), "\r", "")
		if len(val) > 30 {
			val = val[:28] + "..."
		}
		val = strings.ReplaceAll(val, "\n", "↵")
		msg := clr1 + "%s:%s %s %s %s %s%s\n" + clr3
		fmt.Printf(msg, lin, col, ign, tname, scope, clr2, val)
	}
}
