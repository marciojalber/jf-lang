package parse

import (
	"strings"

	"github.com/marciojalber/dml4/src/lexer"
)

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
	sSqlHasValue       bool
}

func (self *Parser) handleStateSqlGlobal(tk lexer.Token) {
	// fmt.Println("State ", self.sSqlGlobalState.Name(), tk)
	switch self.sSqlGlobalState {

	case sSqlGlobalNone:
		if tk.Kind == lexer.T_IDENT {
			switch stmt := strings.ToUpper(tk.Val); stmt {
			case "CREATE":
				self.sSqlGlobalState = sSqlGlobalCreate

			case "INSERT", "REPLACE", "UPDATE", "DELETE", "SELECT":
				if stmt == "SELECT" {
					self.sSqlQueryState = sSqlQuerySelect
				}

				self.addState(StateSqlQuery)
				self.sSqlQueryArgs = map[string][]int{}
				self.sSqlQueryCols = map[string]sSqlQueryCol{}
				self.sSqlQuerySql = tk.Val
				self.sSqlQueryStmt = stmt
			}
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
			self.sSqlTableAdd()
		}
	}
}

func (self *Parser) sSqlTableAdd() {
	if self.sSqlHasValue {
		self.addIR("items-sep")
	}

	self.sSqlHasValue = true

	self.addIR("obj-ini")
	self.addIR("obj-prop stmt")
	self.addValIR(lexer.T_VAL_STR, "createTable")
	self.addIR("items-sep")
	self.addIR("obj-prop tableName")
	self.addValIR(lexer.T_VAL_STR, self.sSqlGlobalTbName)

	if self.sSqlGlobalComment != "" {
		self.addIR("items-sep")
		self.addIR("obj-prop Comment")
		self.addValIR(lexer.T_VAL_STR, self.sSqlGlobalComment)
	}

	self.addIR("items-sep")
	self.addIR("obj-prop Fields")
	if len(self.sSqlFields) == 0 {
		self.addIR("obj-empty")
	} else {
		self.addIR("obj-ini")
		self.sSqlTableAddFields()
		self.addIR("obj-end")
	}

	self.addIR("obj-end") // }

	self.sSqlGlobalTemp = false
	self.sSqlGlobalTbName = ""
	self.sSqlGlobalTbEngine = ""
	self.sSqlGlobalComment = ""
	self.sSqlFields = []sSqlField{}

	self.sSqlGlobalState = sSqlGlobalNone
}

func (self *Parser) sSqlTableAddFields() {
	for iField, field := range self.sSqlFields {
		self.addIR("obj-prop " + field.Name) // propName {
		self.addIR("obj-ini")
		self.addIR("obj-prop type")
		self.addValIR(lexer.T_VAL_STR, field.Type)

		if field.Size != "" {
			self.addIR("items-sep")
			self.addIR("obj-prop size")
			self.addValIR(lexer.T_VAL_INT, field.Size)
		}

		if field.Decimals != "" {
			self.addIR("items-sep")
			self.addIR("obj-prop decimals")
			self.addValIR(lexer.T_VAL_INT, field.Decimals)
		}

		if field.Nullable {
			self.addIR("items-sep")
			self.addIR("obj-prop nullable")
			self.addValIR(lexer.T_VAL_BOOL, "true")
		}

		if field.Unsigned {
			self.addIR("items-sep")
			self.addIR("obj-prop unsigned")
			self.addValIR(lexer.T_VAL_BOOL, "true")
		}

		if field.Comment != "" {
			self.addIR("items-sep")
			self.addIR("obj-prop comment")
			self.addValIR(lexer.T_VAL_STR, field.Comment)
		}

		self.addIR("obj-end") // }

		if iField+1 != len(self.sSqlFields) {
			self.addIR("items-sep")
		}
	}
}
