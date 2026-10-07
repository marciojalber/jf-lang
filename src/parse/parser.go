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
	stmts      []string

	code    []string
	codeGen gogen.CodeGen
}

var (
	stmtParsers = map[ParserState]map[lexer.TokenKind]func(*Parser){
		StateGlobal: {
			lexer.T_MOD:   parseMod,
			lexer.T_DEF:   parseStructIni,
			lexer.T_IDENT: parseStructUse,
		},
		StateStructDef: {
			lexer.T_IDENT:       parseStructPropAdd,
			lexer.T_CLOSE_CURLY: parseStructEnd,
		},
		StateStructUse: {
			lexer.T_IDENT:       parseStructPropInfo,
			lexer.T_CLOSE_CURLY: parseStructEnd,
		},
	}
)

func NewParser(tokens []lexer.Token) Parser {
	return Parser{
		Tokens: tokens,
	}
}

func (self *Parser) Parse() {
	for self.cursor < len(self.Tokens) {
		tk := self.Tokens[self.cursor]
		if tk.Ignore || tk.Kind == lexer.T_EOL {
			self.cursor++
			continue
		}

		if fnParse, ok := stmtParsers[self.stateCur][tk.Kind]; ok {
			fnParse(self)
			cur_tk := self.consume(true)
			if cur_tk.Kind != 0 && cur_tk.Kind != lexer.T_EOL {
				fmt.Println("Was expected end of line here.")
				self.consumeUtil(lexer.T_EOL)
			}
			continue
		}

		msg := "Parse not found for [%s]."
		msg = fmt.Sprintf(msg, tk.Val)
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

func parseMod(p *Parser) {
	mod := p.consume(false)
	p.addLine(p.codeGen.GenMod(mod.Val))
}

func parseStructIni(p *Parser) {
	struct_name := p.consume(false)
	new_state := p.consume(false)
	line := p.codeGen.GenStructDef(struct_name.Val)
	p.addLine(line)

	if new_state.Kind != lexer.T_OPEN_CURLY {
		msg := "Was expected `%s` here."
		msg = fmt.Sprintf(msg, lexer.T_OPEN_CURLY.Pattern())
		fmt.Println(msg)
	}

	p.addState(StateStructDef)
}

func parseStructPropAdd(p *Parser) {
	prop_name := p.Tokens[p.cursor]
	prop_type := p.consume(false)
	line := p.codeGen.GenStructPropAdd(prop_name.Val, prop_type.Val)
	p.addLine(line)
}

func parseStructEnd(p *Parser) {
	line := p.codeGen.GenStructEnd()
	p.addLine(line)
	p.retrieveState()
}

func parseStructUse(p *Parser) {
	struct_name := p.Tokens[p.cursor]
	instance_name := p.consume(false)
	new_state := p.consume(false)

	if new_state.Kind != lexer.T_OPEN_CURLY {
		msg := "Was expected `%s` here."
		msg = fmt.Sprintf(msg, lexer.T_OPEN_CURLY.Pattern())
		fmt.Println(msg)
	}

	line := p.codeGen.GenStructIni(struct_name.Val, instance_name.Val)
	p.addLine(line)
	p.addState(StateStructUse)
}

func parseStructPropInfo(p *Parser) {
	prop_name := p.Tokens[p.cursor]
	prop_val := p.consume(false)
	is_string := prop_val.Kind == lexer.T_STR
	line := p.codeGen.GenStructPropInfo(prop_name.Val, prop_val.Val, is_string)
	p.addLine(line)
}

func (self Parser) DebugCode() {
	fmt.Println("\nCODE:")
	for _, line := range self.code {
		fmt.Println(line)
	}
	fmt.Println()
}
