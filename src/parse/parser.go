package parse

import (
	"fmt"

	"github.com/marciojalber/dml4/src/codegen/gogen"
	"github.com/marciojalber/dml4/src/lexer"
)

type Parser struct {
	cursor int
	Tokens []lexer.Token

	stateQueue []ParserState
	stateCur   ParserState

	constsBool  map[string]TableVal[bool]
	constsInt   map[string]TableVal[int]
	constsFloat map[string]TableVal[float64]
	constsStr   map[string]TableVal[string]

	code    []string
	codeGen gogen.CodeGen
}

func NewParser(tokens []lexer.Token, target string) Parser {
	return Parser{
		Tokens:      tokens,
		constsBool:  map[string]TableVal[bool]{},
		constsInt:   map[string]TableVal[int]{},
		constsFloat: map[string]TableVal[float64]{},
		constsStr:   map[string]TableVal[string]{},
	}
}

func (self *Parser) Parse() {
	for self.cursor < len(self.Tokens) {
		tk := self.Tokens[self.cursor]
		if tk.Ignore || tk.Kind == lexer.T_EOL {
			self.cursor++
			continue
		}

		if fnParse, ok := stmtHandlers[self.stateCur][tk.Kind]; ok {
			fnParse(self)
			cur_tk := self.consume(true)
			if cur_tk.Kind != 0 && cur_tk.Kind != lexer.T_EOL {
				fmt.Println("Was expected end of line here.")
				self.consumeUtil(lexer.T_EOL)
			}
			continue
		}

		msg := "Parse not found for [%s] at [%s] state."
		msg = fmt.Sprintf(msg, tk.Kind.Name(), self.stateCur.Name())
		fmt.Println(msg)
		self.consumeUtil(lexer.T_EOL)
	}
}

func (self *Parser) consume(accept_eol bool) lexer.Token {
	for {
		next_cursor := self.cursor + 1
		if next_cursor >= len(self.Tokens) {
			self.cursor++
			break
		}

		tk := self.Tokens[next_cursor]
		if !accept_eol && tk.Kind == lexer.T_EOL {
			return lexer.Token{}
		}

		self.cursor++
		if !tk.Ignore {
			return tk
		}
	}

	return lexer.Token{}
}

func (self *Parser) consumeUtil(kinds ...lexer.TokenKind) lexer.Token {
	for {
		self.cursor++
		if self.cursor >= len(self.Tokens) {
			break
		}

		tk := self.Tokens[self.cursor]
		if !tk.Ignore {
			for _, kind := range kinds {
				if tk.Kind == kind {
					return tk
				}
			}
		}
	}

	return lexer.Token{}
}

func (self *Parser) addLine(line string) {
	self.code = append(self.code, line)
}

func (self Parser) DebugCode() {
	fmt.Println("\nCODE:")
	for _, line := range self.code {
		fmt.Println(line)
	}
	fmt.Println()

	fmt.Println(self.constsBool)
	fmt.Println(self.constsInt)
	fmt.Println(self.constsFloat)
	fmt.Println(self.constsStr)
	fmt.Println()
}
