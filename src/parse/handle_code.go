package parse

import (
	"fmt"

	"github.com/marciojalber/dml4/src/basegen"
	"github.com/marciojalber/dml4/src/lexer"
)

var (
	stmtCodeHandlers = HandlersMap[basegen.CodeGenerator]{
		// Basic states
		StateGlobal: {
			lexer.T_MOD:    handleMod,
			lexer.T_STRUCT: handleStructIni,
			lexer.T_IDENT:  handleStructUse,
		},

		// Code states
		StateCodeStructDef: {
			lexer.T_IDENT:       handleStructAddProp,
			lexer.T_CLOSE_CURLY: handleStructEnd,
		},
	}
)

func handleMod(p *Parser) {
	mod := p.consume(false)
	p.genCode.GenMod(mod.Val)
}

func handleStructIni(p *Parser) {
	struct_name := p.consume(false)
	new_state := p.consume(false)
	p.genCode.GenStructDef(struct_name.Val)

	if new_state.Kind != lexer.T_OPEN_CURLY {
		msg := "Was expected `%s` here."
		msg = fmt.Sprintf(msg, lexer.T_OPEN_CURLY.Pattern())
		fmt.Println(msg)
	}

	p.addState(StateCodeStructDef)
}

func handleStructAddProp(p *Parser) {
	prop_name := p.Tokens[p.cursor]
	prop_type := p.consume(false)
	p.genCode.GenStructAddProp(prop_name.Val, prop_type.Val)
}

func handleStructEnd(p *Parser) {
	p.genCode.GenStructEnd()
	p.retrieveState()
}

func handleStructUse(p *Parser) {
	struct_name := p.Tokens[p.cursor]
	instance_name := p.consume(false)
	new_state := p.consume(false)

	if new_state.Kind != lexer.T_OPEN_CURLY {
		msg := "Was expected `%s` here."
		msg = fmt.Sprintf(msg, lexer.T_OPEN_CURLY.Pattern())
		fmt.Println(msg)
	}

	p.genCode.GenStructIni(struct_name.Val, instance_name.Val)
	p.addState(StateCodeStructUsing)
}

func handleStructUseEnd(p *Parser) {
	p.retrieveState()
}

func handleStructPropInfo(p *Parser) {
	prop_name := p.Tokens[p.cursor]
	prop_val := p.consume(false)
	is_string := prop_val.Kind == lexer.T_VAL_STR
	p.genCode.GenStructInfoProp(prop_name.Val, prop_val.Val, is_string)
}
