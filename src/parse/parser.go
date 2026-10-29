package parse

import (
	"github.com/marciojalber/dml4/src/basegen"
	"github.com/marciojalber/dml4/src/lexer"
)

type Parser struct {
	cursor  int
	scanner lexer.Scanner
	Consts  map[string]basegen.Value

	kind ParserKind

	HandlerStack []StateHandler
	irs          []string
	errors       []lexer.TokenErr
}

func NewParser(scanner lexer.Scanner, kind basegen.GenKind) *Parser {
	parser := &Parser{
		scanner: scanner,
		Consts:  map[string]basegen.Value{},
	}

	switch kind {

	case basegen.GenData:
		parser.kind = DataParser
		parser.addHandler(&DataHandlerGlobal{})

	case basegen.GenCode:
		parser.kind = CodeParser
		parser.addHandler(&CodeHandlerGlobal{})
	}

	return parser
}

func (self *Parser) Parse() bool {
	tot := len(self.scanner.Tokens())
	for self.cursor < tot {
		tk := self.scanner.Tokens()[self.cursor]
		if tk.Ignore {
			self.cursor++
			continue
		}

		p := self.getHandler()
		p.parse()
		self.cursor++
	}

	return len(self.errors) == 0
}

func (self *Parser) addError(msg string, lin, col int) {
	self.errors = append(self.errors, lexer.TokenErr{
		Lin: lin,
		Col: col,
		Msg: msg,
	})
}

func (self *Parser) addHandler(newHandler StateHandler) {
	newHandler.setParser(self)
	self.HandlerStack = append(self.HandlerStack, newHandler)
}

func (self *Parser) getHandler() StateHandler {
	return self.HandlerStack[len(self.HandlerStack)-1]
}

func (self *Parser) changeHandler(newHandler StateHandler) {
	newHandler.setParser(self)
	self.HandlerStack[len(self.HandlerStack)-1] = newHandler
}

func (self *Parser) subHandler() {
	tot := len(self.HandlerStack)
	if tot == 0 {
		tk := self.getToken()
		self.addError("No parser in the stack to subtract.", tk.Lin, tk.Col)
		return
	}

	self.HandlerStack = self.HandlerStack[:tot-1]
}

func (self *Parser) getToken() lexer.Token {
	return self.scanner.Tokens()[self.cursor]
}

func (self *Parser) consume() lexer.Token {
	for {
		self.cursor++
		if self.cursor >= len(self.scanner.Tokens()) {
			break
		}

		if self.scanner.Tokens()[self.cursor].Ignore {
			continue
		}

		return self.scanner.Tokens()[self.cursor]
	}

	return lexer.Token{}
}

func (self *Parser) addIR(ir string) {
	self.irs = append(self.irs, ir)
}

func (self *Parser) GetResult() []string {
	return self.irs
}
