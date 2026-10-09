package parse

import (
	"fmt"
	"log"
	"strconv"

	"github.com/marciojalber/dml4/src/codegen"
	"github.com/marciojalber/dml4/src/lexer"
)

var (
	stmtHandlers = map[ParserState]map[lexer.TokenKind]func(*Parser){
		StateGlobal: {
			lexer.T_CONST:  handleConst,
			lexer.T_MOD:    handleMod,
			lexer.T_STRUCT: handleStructIni,
			lexer.T_IDENT:  handleStructUse,
			lexer.T_EXPORT: handleExportIni,
		},
		StateStructDef: {
			lexer.T_IDENT:       handleStructPropAdd,
			lexer.T_CLOSE_CURLY: handleStructEnd,
		},
		StateStructUse: {
			lexer.T_IDENT:       handleStructPropInfo,
			lexer.T_CLOSE_CURLY: handleStructEnd,
		},
		StateExporting: {
			lexer.T_CLOSE_CURLY: handleExportEnd,
			lexer.T_IDENT:       handleStructPropInfo,
		},
	}
)

func handleConst(p *Parser) {
	name := p.consume(false)
	val := p.consume(false)

	switch val.Kind {

	case lexer.T_VAL_BOOL:
		if val.Val == "true" {
			p.Consts[name.Val] = codegen.Value{
				Kind: lexer.T_VAL_BOOL,
				Int:  1,
			}
		} else {
			p.Consts[name.Val] = codegen.Value{
				Kind: lexer.T_VAL_BOOL,
				Int:  0,
			}
		}

	case lexer.T_VAL_INT:
		val_int, _ := strconv.Atoi(val.Val)
		p.Consts[name.Val] = codegen.Value{
			Kind: lexer.T_VAL_INT,
			Int:  int64(val_int),
		}

	case lexer.T_VAL_FLOAT:
		val_float, _ := strconv.ParseFloat(val.Val, 64)
		p.Consts[name.Val] = codegen.Value{
			Kind:  lexer.T_VAL_FLOAT,
			Float: float64(val_float),
		}

	case lexer.T_VAL_STR:
		p.Consts[name.Val] = codegen.Value{
			Kind: lexer.T_VAL_STR,
			Str:  val.Val,
		}

	default:
		msg := "[%d:%d] Type '%s' don't supported for consts."
		log.Fatalf(msg, val.Lin, val.Col, val.Val)
	}
}

func handleMod(p *Parser) {
	mod := p.consume(false)
	p.codeGen.GenMod(mod.Val)
}

func handleStructIni(p *Parser) {
	struct_name := p.consume(false)
	new_state := p.consume(false)
	p.codeGen.GenStructDef(struct_name.Val)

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
	p.codeGen.GenStructPropAdd(prop_name.Val, prop_type.Val)
}

func handleStructEnd(p *Parser) {
	p.codeGen.GenStructEnd()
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

	p.codeGen.GenStructIni(struct_name.Val, instance_name.Val)
	p.addState(StateStructUse)
}

func handleStructPropInfo(p *Parser) {
	prop_name := p.Tokens[p.cursor]
	prop_val := p.consume(false)
	is_string := prop_val.Kind == lexer.T_VAL_STR
	p.codeGen.GenStructPropInfo(prop_name.Val, prop_val.Val, is_string)
}

func handleExportIni(p *Parser) {
	el_name := p.consume(false)
	p.consume(false)
	p.codeGen.GenExport(el_name.Val)

	p.addState(StateExporting)
}

func handleExportEnd(p *Parser) {
	p.codeGen.GenExportEnd()
	p.retrieveState()
}
