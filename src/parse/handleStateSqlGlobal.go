package parse

import "github.com/marciojalber/dml4/src/lexer"

type sStateSqlGlobal uint8

const (
	sSqlGlobalNone sStateSqlGlobal = iota
	sSqlGlobalCreate
	sSqlGlobalTableWaitName
	sSqlGlobalTableNamed
	sSqlGlobalTableDefined
)

func (state sStateSqlGlobal) Name() string {
	switch state {
	case sSqlGlobalNone:
		return "sSqlGlobalNone"
	case sSqlGlobalCreate:
		return "sSqlGlobalCreate"
	case sSqlGlobalTableWaitName:
		return "sSqlGlobalTableWaitName"
	case sSqlGlobalTableNamed:
		return "sSqlGlobalTableNamed"
	case sSqlGlobalTableDefined:
		return "sSqlGlobalTableDefined"
	default:
		return ""
	}
}

type sSqlTable struct {
	temp    bool
	name    string
	comment string
	fields  []sSqlField
}

type handlerStateSqlGlobal struct {
	sSqlGlobalState    sStateSqlGlobal
	sSqlGlobalTemp     bool
	sSqlGlobalTbName   string
	sSqlGlobalTbEngine string
	sSqlGlobalComment  string

	sSqlTables []sSqlTable
}

func (self *Parser) handleStateSqlGlobal(tk lexer.Token) {
	// fmt.Println("State ", self.sSqlGlobalState.Name(), tk)
	switch self.sSqlGlobalState {

	case sSqlGlobalNone:
		if tk.Kind == lexer.T_IDENT && tk.Val == "CREATE" {
			self.sSqlGlobalState = sSqlGlobalCreate
		}

	case sSqlGlobalCreate:
		if tk.Kind == lexer.T_IDENT {
			switch tk.Val {
			case "TEMPORARY":
				self.sSqlGlobalTemp = true
			case "TABLE":
				self.sSqlGlobalState = sSqlGlobalTableWaitName
			}
		}

	case sSqlGlobalTableWaitName: // TABLE -> tbName
		switch tk.Kind {
		case lexer.T_IDENT, lexer.T_VAL_STR:
			self.sSqlGlobalTbName = tk.Val
			self.sSqlGlobalState = sSqlGlobalTableNamed
		}

	case sSqlGlobalTableNamed: // tbName -> ( or after )
		switch tk.Kind {
		case lexer.T_OPEN_PAREN:
			self.sSqlGlobalState = sSqlGlobalTableDefined
			self.addState(StateSqlTable)
		}

	case sSqlGlobalTableDefined:
		switch tk.Kind {
		case lexer.T_IDENT:
			if tk.Val != "COMMENT" {
				break
			}
			self.consume()
			tk = self.consume()
			if tk.Kind == lexer.T_VAL_STR {
				self.sSqlGlobalComment = tk.Val
			}

		case lexer.T_STMT_END:
			self.sSqlTables = append(self.sSqlTables, sSqlTable{
				temp:    self.sSqlGlobalTemp,
				name:    self.sSqlGlobalTbName,
				comment: self.sSqlGlobalComment,
				fields:  self.sSqlFields,
			})
			self.sSqlFields = []sSqlField{}
			self.restartStateGlobal()
		}
	}
}

func (self *Parser) restartStateGlobal() {
	self.sSqlGlobalState = sSqlGlobalNone
	self.sSqlGlobalTemp = false
	self.sSqlGlobalTbName = ""
	self.sSqlGlobalTbEngine = ""
	self.sSqlGlobalComment = ""
}
