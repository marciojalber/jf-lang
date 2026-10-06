package parse

import (
	"fmt"

	"github.com/marciojalber/dml4/src/lexer"
)

type Parser struct {
	cursor int
	Tokens []lexer.Token

	stateQueue []ParserState
	stateCur   ParserState
	stmts      []string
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

func parseMod(parser *Parser) {
	mod := parser.consume(false)
	parser.stmts = append(parser.stmts, "mod "+mod.Val)
}

func parseStructIni(parser *Parser) {
	struct_name := parser.consume(false)
	new_state := parser.consume(false)
	parser.stmts = append(parser.stmts, "struct_def "+struct_name.Val)

	if new_state.Kind != lexer.T_OPEN_CURLY {
		msg := "Was expected `%s` here."
		msg = fmt.Sprintf(msg, lexer.T_OPEN_CURLY.Pattern())
		fmt.Println(msg)
	}

	parser.addState(StateStructDef)
}

func parseStructPropAdd(parser *Parser) {
	prop_name := parser.Tokens[parser.cursor]
	prop_type := parser.consume(false)
	stmt := "struct_prop_add %s %s"
	stmt = fmt.Sprintf(stmt, prop_name.Val, prop_type.Val)
	parser.stmts = append(parser.stmts, stmt)
}

func parseStructEnd(self *Parser) {
	self.stmts = append(self.stmts, "struct_end")
	self.retrieveState()
}

func parseStructUse(self *Parser) {
	struct_name := self.Tokens[self.cursor]
	instance_name := self.consume(false)
	new_state := self.consume(false)
	self.stmts = append(self.stmts, "struct_ini "+struct_name.Val+" "+instance_name.Val)

	if new_state.Kind != lexer.T_OPEN_CURLY {
		msg := "Was expected `%s` here."
		msg = fmt.Sprintf(msg, lexer.T_OPEN_CURLY.Pattern())
		fmt.Println(msg)
	}

	self.addState(StateStructUse)
}

func parseStructPropInfo(parser *Parser) {
	prop_name := parser.Tokens[parser.cursor]
	prop_val := parser.consume(false)
	typ := "0"
	if prop_val.Kind == lexer.T_STR {
		typ = "1"
		prop_val.Val = fmt.Sprint([]byte(prop_val.Val))
		prop_val.Val = prop_val.Val[1 : len(prop_val.Val)-1]
	}
	stmt := "struct_prop_info %s %s %s"
	stmt = fmt.Sprintf(stmt, prop_name.Val, typ, prop_val.Val)
	parser.stmts = append(parser.stmts, stmt)
}

func (self Parser) DebugSTMT() {
	fmt.Println("\nSTATEMENTS:")
	for _, stmt := range self.stmts {
		fmt.Println(stmt)
	}
	fmt.Println()
}

func (self Parser) STMTs() []string {
	return self.stmts
}
