package parse

import (
	"fmt"
	"strings"

	"github.com/marciojalber/dml4/src/lexer"
)

type sSqlQueryState uint8

const (
	sSqlQueryNone sSqlQueryState = iota
	sSqlQuerySelect
)

type handlerStateSqlQuery struct {
	sSqlQueryState      sSqlQueryState
	sSqlQueryStmt       string
	sSqlQuerySql        string
	sSqlQueryLastIdent  string
	sSqlQueryParen      int
	sSqlQueryCols       map[string]sSqlQueryCol
	sSqlQueryParams     []string
	sSqlQueryAvoidSpace bool
}

type sSqlQueryCol struct {
	source string
	col    string
}

func (self *Parser) handleStateSqlQuery(tk lexer.Token) {
	switch tk.Kind {
	case lexer.T_PARAM:
		if !self.sSqlQueryAvoidSpace {
			self.sSqlQuerySql += " "
		}
		self.sSqlQuerySql += "?"
		self.sSqlQueryParams = append(self.sSqlQueryParams, tk.Val)
		return
	case lexer.T_STMT_END:
		self.sSqlQueryAddQuery()
		self.shiftState()
		return
	case lexer.T_SEP,
		lexer.T_OPEN_PAREN,
		lexer.T_OPEN_ARGS,
		lexer.T_CLOSE_PAREN,
		lexer.T_EOL:
	default:
		if !self.sSqlQueryAvoidSpace {
			self.sSqlQuerySql += " "
		}
	}

	self.sSqlQuerySql += tk.Val
	self.sSqlQueryAvoidSpace = false

	switch tk.Kind {
	case lexer.T_OPEN_PAREN,
		lexer.T_OPEN_ARGS,
		lexer.T_EOL:
		self.sSqlQueryAvoidSpace = true
	}

	if self.sSqlQueryState != sSqlQuerySelect {
		return
	}

	switch tk.Kind {

	case lexer.T_OPEN_ARGS,
		lexer.T_OPEN_PAREN:
		self.sSqlQueryParen++

	case lexer.T_CLOSE_PAREN:
		self.sSqlQueryParen--
		if self.sSqlQueryParen == 0 {
			self.sSqlQueryLastIdent = ""
		}

	case lexer.T_IDENT:
		if self.sSqlQueryParen != 0 {
			return
		}

		if strings.ToUpper(tk.Val) != "FROM" {
			self.sSqlQueryLastIdent = tk.Val
			return
		}

		self.sSqlQueryState = sSqlQueryNone
		if self.sSqlQueryLastIdent == "" {
			return
		}

		if _, ok := self.sSqlQueryCols[self.sSqlQueryLastIdent]; ok {
			msg := "Col [%s] already used in the SQL."
			msg = fmt.Sprintf(msg, self.sSqlQueryLastIdent)
			self.addError(msg)
		}

		self.sSqlQueryCols[self.sSqlQueryLastIdent] = sSqlQueryCol{
			source: "",
			col:    tk.Val,
		}
		self.sSqlQueryLastIdent = ""

	case lexer.T_SEP:
		if self.sSqlQueryParen != 0 {
			return
		}

		if self.sSqlQueryLastIdent == "" {
			return
		}

		if _, ok := self.sSqlQueryCols[self.sSqlQueryLastIdent]; ok {
			msg := "Col [%s] already used in the SQL."
			msg = fmt.Sprintf(msg, self.sSqlQueryLastIdent)
			self.addError(msg)
		}

		self.sSqlQueryCols[self.sSqlQueryLastIdent] = sSqlQueryCol{
			source: "",
			col:    self.sSqlQueryLastIdent,
		}
		self.sSqlQueryLastIdent = ""
	}
}

func (self *Parser) sSqlQueryAddQuery() {
	self.addIR("obj-ini")
	self.addIR("obj-prop stmt")
	self.addValIR(lexer.T_VAL_STR, self.sSqlQueryStmt)

	if len(self.sSqlQueryCols) != 0 {
		self.addIR("items-sep")
		self.addIR("obj-prop cols")
		self.addIR("list-ini")
		tot := len(self.sSqlQueryCols)
		i := 0
		for colNm := range self.sSqlQueryCols {
			self.addValIR(lexer.T_VAL_STR, colNm)
			i++
			if i < tot {
				self.addIR("items-sep")
			}
		}
		self.addIR("list-end")
	}

	totParams := len(self.sSqlQueryParams)
	self.addIR("items-sep")
	self.addIR("obj-prop hasParams")
	if totParams == 0 {
		self.addValIR(lexer.T_VAL_BOOL, "false")
	} else {
		self.addValIR(lexer.T_VAL_BOOL, "true")
		self.addIR("items-sep")
		self.addIR("obj-prop params")
		self.addIR("list-ini")
		i := 0
		for _, param := range self.sSqlQueryParams {
			i++
			self.addValIR(lexer.T_VAL_STR, param)
			if i != totParams {
				self.addIR("items-sep")
			}
		}
		self.addIR("list-end")
	}

	self.addIR("items-sep")
	self.addIR("obj-prop sql")
	self.addValIR(lexer.T_VAL_STR, self.sSqlQuerySql)
	self.addIR("obj-end")

	self.sSqlQueryReset()
}

func (self *Parser) sSqlQueryReset() {
	self.sSqlQueryState = sSqlQueryNone
	self.sSqlQueryStmt = ""
	self.sSqlQuerySql = ""
	self.sSqlQueryLastIdent = ""
	self.sSqlQueryParen = 0
	self.sSqlQueryAvoidSpace = false
	self.sSqlQueryParams = []string{}
	self.sSqlQueryCols = nil
}
