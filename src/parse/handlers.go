package parse

import (
	"fmt"

	"github.com/marciojalber/dml4/src/basegen"
	"github.com/marciojalber/dml4/src/lexer"
)

type HandlersMap[T any] map[ParserState]map[lexer.TokenKind]func(*Parser[T])

var (
	stmtDataHandlers = HandlersMap[basegen.DataGenerator]{
		// Basic states
		StateGlobal: {
			lexer.T_EXPORT: handleExportIni,
		},

		// Data states
		StateDataExporting: {
			lexer.T_IDENT:       handleStructPropInfo,
			lexer.T_CLOSE_CURLY: handleExportEnd,
		},
		StateDataObject: {},
		StateDataList:   {},
	}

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

func handleExportIni[T any](p *Parser[T]) {
	el_name := p.consume(false)
	p.consume(false)
	(*p.genData).GenExportIni(el_name.Val)

	p.addState(StateDataExporting)
}

func handleExportEnd(p *Parser[basegen.DataGenerator]) {
	(*p.genData).GenExportEnd()
	p.retrieveState()
}

func handleMod(p *Parser[basegen.CodeGenerator]) {
	mod := p.consume(false)
	(*p.genCode).GenMod(mod.Val)
}

func handleStructIni(p *Parser[basegen.CodeGenerator]) {
	struct_name := p.consume(false)
	new_state := p.consume(false)
	(*p.genCode).GenStructDef(struct_name.Val)

	if new_state.Kind != lexer.T_OPEN_CURLY {
		msg := "Was expected `%s` here."
		msg = fmt.Sprintf(msg, lexer.T_OPEN_CURLY.Pattern())
		fmt.Println(msg)
	}

	p.addState(StateCodeStructDef)
}

func handleStructAddProp(p *Parser[basegen.CodeGenerator]) {
	prop_name := p.Tokens[p.cursor]
	prop_type := p.consume(false)
	(*p.genCode).GenStructAddProp(prop_name.Val, prop_type.Val)
}

func handleStructEnd(p *Parser[basegen.CodeGenerator]) {
	(*p.genCode).GenStructEnd()
	p.retrieveState()
}

func handleStructUse(p *Parser[basegen.CodeGenerator]) {
	struct_name := p.Tokens[p.cursor]
	instance_name := p.consume(false)
	new_state := p.consume(false)

	if new_state.Kind != lexer.T_OPEN_CURLY {
		msg := "Was expected `%s` here."
		msg = fmt.Sprintf(msg, lexer.T_OPEN_CURLY.Pattern())
		fmt.Println(msg)
	}

	(*p.genCode).GenStructIni(struct_name.Val, instance_name.Val)
	p.addState(StateCodeStructUsing)
}

func handleStructPropInfo(p *Parser[basegen.CodeGenerator]) {
	prop_name := p.Tokens[p.cursor]
	prop_val := p.consume(false)
	is_string := prop_val.Kind == lexer.T_VAL_STR
	(*p.genCode).GenStructInfoProp(prop_name.Val, prop_val.Val, is_string)
}
