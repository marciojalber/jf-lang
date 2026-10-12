package parse

import (
	"fmt"
	"log"

	"github.com/marciojalber/dml4/src/basegen"
	"github.com/marciojalber/dml4/src/lexer"
)

type Parser struct {
	cursor int
	Tokens []lexer.Token
	Consts map[string]basegen.Value

	kind    ParserKind
	genData basegen.DataGenerator
	genCode basegen.CodeGenerator

	HandlerQueue []StateHandler
	irs          []string
}

func NewParser(tokens []lexer.Token, generic_gen any) *Parser {
	parser := &Parser{
		Tokens: tokens,
		Consts: map[string]basegen.Value{},
	}

	switch generic_gen := generic_gen.(type) {

	case basegen.DataGenerator:
		parser.kind = DataParser
		parser.genData = generic_gen
		parser.addHandler(&DataHandlerGlobal{})

	case basegen.CodeGenerator:
		parser.kind = CodeParser
		parser.genCode = generic_gen
		parser.addHandler(&CodeHandlerGlobal{})
	}

	return parser
}

func (self *Parser) Parse() {
	for self.cursor < len(self.Tokens) {
		tk := self.Tokens[self.cursor]
		if tk.Ignore {
			self.cursor++
			continue
		}

		p := self.getHandler()
		p.parse()
		self.cursor++
	}

	switch self.kind {
	case DataParser:
		self.genData.Translate(self.irs)
	case CodeParser:
		self.genCode.Translate(self.irs)
	}
}

func (self *Parser) addHandler(newHandler StateHandler) {
	newHandler.setParser(self)
	self.HandlerQueue = append(self.HandlerQueue, newHandler)
}

func (self *Parser) getHandler() StateHandler {
	return self.HandlerQueue[len(self.HandlerQueue)-1]
}

func (self *Parser) changeHandler(newHandler StateHandler) {
	newHandler.setParser(self)
	self.HandlerQueue[len(self.HandlerQueue)-1] = newHandler
}

func (self *Parser) subHandler() {
	tot := len(self.HandlerQueue)
	if tot == 0 {
		log.Fatal("No parser in the queue to subtract.")
	}

	self.HandlerQueue = self.HandlerQueue[:tot-1]
}

func (self *Parser) getToken() lexer.Token {
	return self.Tokens[self.cursor]
}

func (self *Parser) consume() lexer.Token {
	for {
		self.cursor++
		if self.cursor >= len(self.Tokens) {
			break
		}

		if self.Tokens[self.cursor].Ignore {
			continue
		}

		return self.Tokens[self.cursor]
	}

	return lexer.Token{}
}

func (self *Parser) addIR(ir string) {
	self.irs = append(self.irs, ir)
}

func (self *Parser) GetResult() string {
	switch self.kind {

	case DataParser:
		return self.genData.GetData()

	case CodeParser:
		return self.genCode.GetCode()

	default:
		return ""
	}
}

func (self *Parser) DebugValues() {
	fmt.Println("\nCONSTANTS:")
	fmt.Println(self.Consts)
	fmt.Println()
}

func (self *Parser) DebugContent() {
	switch self.kind {

	case DataParser:
		fmt.Println("\nDATA:")
		fmt.Println(self.genData.GetData())

	case CodeParser:
		fmt.Println("\nCODE:")
		fmt.Println(self.genCode.GetCode())
	}

	fmt.Println()
}
