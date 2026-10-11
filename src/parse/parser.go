package parse

import (
	"fmt"
	"log"
	"strconv"

	"github.com/marciojalber/dml4/src/basegen"
	"github.com/marciojalber/dml4/src/lexer"
)

type ParserKind uint8

const (
	DataParser ParserKind = iota
	CodeParser
)

func (self ParserKind) Name() string {
	switch self {
	case DataParser:
		return "DataParser"
	case CodeParser:
		return "CodeParser"
	default:
		return ""
	}
}

type Parser struct {
	cursor int
	Tokens []lexer.Token

	stateQueue []ParserState
	stateCur   ParserState

	Consts map[string]basegen.Value

	kind    ParserKind
	genData basegen.DataGenerator
	genCode basegen.CodeGenerator
}

func NewParser(tokens []lexer.Token, generic_gen any) *Parser {
	parser := &Parser{
		Tokens:   tokens,
		stateCur: StateGlobal,
		Consts:   map[string]basegen.Value{},
	}

	switch generic_gen := generic_gen.(type) {

	case basegen.DataGenerator:
		parser.kind = DataParser
		parser.genData = generic_gen

	case basegen.CodeGenerator:
		parser.kind = CodeParser
		parser.genCode = generic_gen
	}

	return parser
}

func (self *Parser) HandleStmt() bool {
	return false
}

func (self *Parser) Parse() {
	for self.cursor < len(self.Tokens) {
		tk := self.Tokens[self.cursor]
		if tk.Ignore || tk.Kind == lexer.T_EOL {
			self.cursor++
			continue
		}

		switch self.kind {

		case DataParser:
			if fnParse, ok := stmtDataHandlers[self.stateCur][tk.Kind]; ok {
				fnParse(self)
				self.consume(true)
				continue
			}

		case CodeParser:
			if fnParse, ok := stmtCodeHandlers[self.stateCur][tk.Kind]; ok {
				fnParse(self)
				self.consume(true)
				continue
			}
		}

		msg := "[%s.%s] has not parse method."
		msg = fmt.Sprintf(msg, self.stateCur.Name(), tk.Kind.Name())
		fmt.Println(msg)
		self.consumeUtil(lexer.T_EOL)
	}
}

func (self *Parser) handleConst() {
	name := self.consume(false)
	val := self.consume(false)

	switch val.Kind {

	case lexer.T_VAL_BOOL:
		if val.Val == "true" {
			self.Consts[name.Val] = basegen.Value{
				Kind: lexer.T_VAL_BOOL,
				Int:  1,
			}
		} else {
			self.Consts[name.Val] = basegen.Value{
				Kind: lexer.T_VAL_BOOL,
				Int:  0,
			}
		}

	case lexer.T_VAL_INT:
		val_int, _ := strconv.Atoi(val.Val)
		self.Consts[name.Val] = basegen.Value{
			Kind: lexer.T_VAL_INT,
			Int:  int64(val_int),
		}

	case lexer.T_VAL_FLOAT:
		val_float, _ := strconv.ParseFloat(val.Val, 64)
		self.Consts[name.Val] = basegen.Value{
			Kind:  lexer.T_VAL_FLOAT,
			Float: float64(val_float),
		}

	case lexer.T_VAL_STR:
		self.Consts[name.Val] = basegen.Value{
			Kind: lexer.T_VAL_STR,
			Str:  val.Val,
		}

	default:
		msg := "[%d:%d] Type '%s' don't supported for consts."
		log.Fatalf(msg, val.Lin, val.Col, val.Val)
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
		fmt.Print(self.genData.GetData())

	case CodeParser:
		fmt.Println("\nCODE:")
		fmt.Print(self.genCode.GetCode())
	}

	fmt.Println()
}
