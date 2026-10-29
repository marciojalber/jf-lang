package parse_sql

import (
	"github.com/marciojalber/dml4/src/lexer"
)

type sGlobalState uint8

const (
	sGlobalNone sGlobalState = iota
	sGlobalCreate
	sGlobalTableWaitName
	sGlobalTableNamed
	sGlobalTableDefined
)

func (state sGlobalState) Name() string {
	switch state {
	case sGlobalNone:
		return "sGlobalNone"
	case sGlobalCreate:
		return "sGlobalCreate"
	case sGlobalTableWaitName:
		return "sGlobalTableWaitName"
	case sGlobalTableNamed:
		return "sGlobalTableNamed"
	case sGlobalTableDefined:
		return "sGlobalTableDefined"
	default:
		return ""
	}
}

type Table struct {
	temp    bool
	name    string
	comment string
	fields  []Field
}

type handlerStateGlobal struct {
	sGlobalState    sGlobalState
	sGlobalTemp     bool
	sGlobalTbName   string
	sGlobalTbEngine string
	sGlobalComment  string

	tables []Table
}

func (self *Parser) handleStateGlobal(tk lexer.Token) {
	// fmt.Println("State ", self.sGlobalState.Name(), tk)
	switch self.sGlobalState {

	case sGlobalNone:
		if tk.Kind == lexer.T_IDENT && tk.Val == "CREATE" {
			self.sGlobalState = sGlobalCreate
		}

	case sGlobalCreate:
		if tk.Kind == lexer.T_IDENT {
			switch tk.Val {
			case "TEMPORARY":
				self.sGlobalTemp = true
			case "TABLE":
				self.sGlobalState = sGlobalTableWaitName
			}
		}

	case sGlobalTableWaitName: // TABLE -> tbName
		switch tk.Kind {
		case lexer.T_IDENT, lexer.T_VAL_STR:
			self.sGlobalTbName = tk.Val
			self.sGlobalState = sGlobalTableNamed
		}

	case sGlobalTableNamed: // tbName -> ( or after )
		switch tk.Kind {
		case lexer.T_OPEN_PAREN:
			self.sGlobalState = sGlobalTableDefined
			self.addState(StateTable)
		}

	case sGlobalTableDefined:
		switch tk.Kind {
		case lexer.T_IDENT:
			if tk.Val != "COMMENT" {
				break
			}
			self.consume()
			tk = self.consume()
			if tk.Kind == lexer.T_VAL_STR {
				self.sGlobalComment = tk.Val
			}

		case lexer.T_STMT_END:
			self.tables = append(self.tables, Table{
				temp:    self.sGlobalTemp,
				name:    self.sGlobalTbName,
				comment: self.sGlobalComment,
				fields:  self.fields,
			})
			self.fields = []Field{}
			self.restartStateGlobal()
		}
	}
}

func (self *Parser) restartStateGlobal() {
	self.sGlobalState = sGlobalNone
	self.sGlobalTemp = false
	self.sGlobalTbName = ""
	self.sGlobalTbEngine = ""
	self.sGlobalComment = ""
}
