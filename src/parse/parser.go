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
	ParserKindData ParserKind = iota
	ParserKindCode
)

type Parser[T any] struct {
	cursor int
	Tokens []lexer.Token

	stateQueue []ParserState
	stateCur   ParserState

	Consts map[string]basegen.Value

	kind    ParserKind
	genData *basegen.DataGenerator
	genCode *basegen.CodeGenerator
}

func NewParser[T any](tokens []lexer.Token, generic_gen T) Parser[T] {
	parser := Parser[T]{
		Tokens: tokens,
		Consts: map[string]basegen.Value{},
	}

	switch gen := any(generic_gen).(type) {

	case basegen.DataGenerator:
		parser.kind = ParserKindData
		parser.genData = new(gen.(basegen.DataGenerator))

	case basegen.CodeGenerator:
		parser.kind = ParserKindCode
		parser.genCode = new(gen.(basegen.CodeGenerator))
	}
	return parser
}

func (self *Parser[T]) HandleStmt() bool {
	return false
}

func (self *Parser[T]) Parse() {
	for self.cursor < len(self.Tokens) {
		tk := self.Tokens[self.cursor]
		if tk.Ignore || tk.Kind == lexer.T_EOL {
			self.cursor++
			continue
		}

		var ok bool
		switch self.kind {
		case ParserKindData:
			if fnParse, ok1 := stmtDataHandlers[self.stateCur][tk.Kind]; ok1 {
				ok = ok1
				fnParse(self)
			}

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

func (self *Parser[T]) handleConst() {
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

func (self *Parser[T]) consume(accept_eol bool) lexer.Token {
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

func (self *Parser[T]) consumeUtil(kinds ...lexer.TokenKind) lexer.Token {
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

func (self *Parser[T]) GetResult() string {
	switch gen := any(self.gen).(type) {
	case basegen.DataGenerator:
		return gen.(basegen.DataGenerator).GetData()
	case basegen.CodeGenerator:
		return gen.(basegen.CodeGenerator).GetCode()
	default:
		return ""
	}
}

func (self *Parser[T]) DebugValues() {
	fmt.Println("\nCONSTANTS:")
	fmt.Println(self.Consts)
	fmt.Println()
}

func (self *Parser[T]) DebugContent() {
	switch gen := any(self.gen).(type) {
	case basegen.DataGenerator:
		fmt.Println("\nDATA:")
		fmt.Print(gen.(basegen.DataGenerator).GetData())
	case basegen.CodeGenerator:
		fmt.Println("\nCODE:")
		fmt.Print(gen.(basegen.CodeGenerator).GetCode())
	}

	fmt.Println()
}
