package parse

import (
	"github.com/marciojalber/dml4/src/basegen"
	"github.com/marciojalber/dml4/src/lexer"
)

type HandlersMap[T any] map[ParserState]map[lexer.TokenKind]func(*Parser)

var (
	stmtDataHandlers = HandlersMap[basegen.DataGenerator]{
		StateGlobal: {
			lexer.T_EXPORT: handleExportIni,
		},
		StateDataObject: {
			lexer.T_IDENT:       dataHandleObjectAddValue,
			lexer.T_CLOSE_CURLY: dataHandleObjectEnd,
		},
		StateDataObjVal: {
			lexer.T_VAL_BOOL:  dataHandleAddScalarValue,
			lexer.T_VAL_FLOAT: dataHandleAddScalarValue,
			lexer.T_VAL_INT:   dataHandleAddScalarValue,
			lexer.T_VAL_NIL:   dataHandleAddScalarValue,
			lexer.T_VAL_STR:   dataHandleAddScalarValue,
		},
		StateDataObjEnd: {
			lexer.T_SEP:         dataHandleSeparator,
			lexer.T_CLOSE_CURLY: dataHandleObjectEnd,
		},
		StateDataList: {
			lexer.T_OPEN_BRACKET: handleListIni,
			lexer.T_OPEN_CURLY:   handleObjectIni,

			lexer.T_VAL_BOOL:  dataHandleAddScalarValue,
			lexer.T_VAL_FLOAT: dataHandleAddScalarValue,
			lexer.T_VAL_INT:   dataHandleAddScalarValue,
			lexer.T_VAL_NIL:   dataHandleAddScalarValue,
			lexer.T_VAL_STR:   dataHandleAddScalarValue,

			lexer.T_CLOSE_BRACKET: handleListEnd,
		},
		StateDataListEnd: {
			lexer.T_SEP:           dataHandleSeparator,
			lexer.T_CLOSE_BRACKET: dataHandleObjectEnd,
		},
	}
)

func handleExportIni(p *Parser) {
	p.genData.GenExportIni()

	next_tk := p.consume(false)

	switch next_tk.Kind {

	case lexer.T_OPEN_BRACKET:
		handleListIni(p)

	case lexer.T_OPEN_CURLY:
		handleObjectIni(p)

	case lexer.T_VAL_BOOL,
		lexer.T_VAL_FLOAT,
		lexer.T_VAL_INT,
		lexer.T_VAL_NIL,
		lexer.T_VAL_STR:
		dataHandleAddScalarValue(p)
	}
}

func handleObjectIni(p *Parser) {
	p.genData.GenObjectIni()
	p.addState(StateDataObject)
}

func dataHandleObjectAddValue(p *Parser) {
	prop_name := p.Tokens[p.cursor]
	p.genData.GenObjectAddValue(prop_name.Val)
	p.changeState(StateDataObjVal)
}

func dataHandleObjectEnd(p *Parser) {
	p.genData.GenObjectEnd()
	p.retrieveState()

	switch p.stateCur {
	case StateDataObjVal:
		p.changeState(StateDataObjEnd)
	case StateDataList:
		p.changeState(StateDataListEnd)
	}
}

func handleListIni(p *Parser) {
	p.genData.GenListIni()
	p.addState(StateDataList)
}

func handleListEnd(p *Parser) {
	p.genData.GenListEnd()
	p.retrieveState()

	switch p.stateCur {
	case StateDataObjVal:
		p.changeState(StateDataObjEnd)
	case StateDataList:
		p.changeState(StateDataListEnd)
	}
}

func dataHandleSeparator(p *Parser) {
	p.genData.GenAddSeparator()
}

func dataHandleAddScalarValue(p *Parser) {
	prop_val := p.Tokens[p.cursor]
	is_string := prop_val.Kind == lexer.T_VAL_STR
	p.genData.GenAddScalarValue(prop_val.Val, is_string)

	switch p.stateCur {
	case StateDataObjVal:
		p.changeState(StateDataObjEnd)
	case StateDataList:
		p.changeState(StateDataListEnd)
	}
}
