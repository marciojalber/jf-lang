package parse

import (
	"fmt"
	"log"
	"strconv"

	"github.com/marciojalber/dml4/src/lexer"
)

type TableVal[T any] struct {
	Val T
}

var (
	stmtHandlers = map[ParserState]map[lexer.TokenKind]func(*Parser){
		StateGlobal: {
			lexer.T_CONST: handleConst,
			lexer.T_MOD:   handleMod,
			lexer.T_DEF:   handleStructIni,
			lexer.T_IDENT: handleStructUse,
		},
		StateStructDef: {
			lexer.T_IDENT:       handleStructPropAdd,
			lexer.T_CLOSE_CURLY: handleStructEnd,
		},
		StateStructUse: {
			lexer.T_IDENT:       handleStructPropInfo,
			lexer.T_CLOSE_CURLY: handleStructEnd,
		},
	}

	consts_bool  = map[string]TableVal[bool]{}
	consts_int   = map[string]TableVal[int]{}
	consts_float = map[string]TableVal[float64]{}
	consts_str   = map[string]TableVal[string]{}
)

func handleConst(p *Parser) {
	name := p.consume(false)
	val := p.consume(false)

	switch val.Kind {

	case lexer.T_VAL_BOOL:
		consts_bool[name.Val] = TableVal[bool]{Val: val.Val == "true"}

	case lexer.T_VAL_INT:
		val_int, _ := strconv.Atoi(val.Val)
		consts_int[name.Val] = TableVal[int]{Val: val_int}

	case lexer.T_VAL_FLOAT:
		val_float, _ := strconv.ParseFloat(val.Val, 64)
		consts_float[name.Val] = TableVal[float64]{Val: val_float}

	case lexer.T_VAL_STR:
		consts_str[name.Val] = TableVal[string]{Val: val.Val}

	default:
		msg := "[%d:%d] Type '%s' don't supported for consts."
		log.Fatalf(msg, val.Lin, val.Col, val.Val)
	}
}

func handleMod(p *Parser) {
	mod := p.consume(false)
	line := p.codeGen.GenMod(mod.Val)
	p.addLine(line)
}

func handleStructIni(p *Parser) {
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

func handleStructPropAdd(p *Parser) {
	prop_name := p.Tokens[p.cursor]
	prop_type := p.consume(false)
	line := p.codeGen.GenStructPropAdd(prop_name.Val, prop_type.Val)
	p.addLine(line)
}

func handleStructEnd(p *Parser) {
	line := p.codeGen.GenStructEnd()
	p.addLine(line)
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

	line := p.codeGen.GenStructIni(struct_name.Val, instance_name.Val)
	p.addLine(line)
	p.addState(StateStructUse)
}

func handleStructPropInfo(p *Parser) {
	prop_name := p.Tokens[p.cursor]
	prop_val := p.consume(false)
	is_string := prop_val.Kind == lexer.T_VAL_STR
	line := p.codeGen.GenStructPropInfo(prop_name.Val, prop_val.Val, is_string)
	p.addLine(line)
}
