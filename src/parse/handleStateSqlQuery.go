package parse

import (
	"strconv"

	"github.com/marciojalber/dml4/src/lexer"
)

type sSqlQueryState uint8

const (
	sSqlQueryNone sSqlQueryState = iota
	sSqlQuerySelect
	sSqlQueryFrom
)

type handlerStateSqlQuery struct {
	sSqlQueryState      sSqlQueryState
	sSqlQueryStmt       string
	sSqlQuerySql        string
	sSqlQueryArgs       map[string][]int
	sSqlQueryCols       map[string]sSqlQueryCol
	sSqlQueryArgsLen    int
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
		if _, ok := self.sSqlQueryArgs[tk.Val]; !ok {
			self.sSqlQueryArgs[tk.Val] = []int{}
		}
		self.sSqlQueryArgs[tk.Val] = append(self.sSqlQueryArgs[tk.Val], self.sSqlQueryArgsLen)
		self.sSqlQueryArgsLen++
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
}

func (self *Parser) sSqlQueryAddQuery() {
	self.addIR("obj-ini")
	self.addIR("obj-prop stmt")
	self.addValIR(lexer.T_VAL_STR, self.sSqlQueryStmt)

	if len(self.sSqlQueryCols) != 0 {
		self.addIR("items-sep")
		self.addIR("obj-prop cols")
		self.addIR("obj-ini")
		self.addIR("obj-end")
	}

	self.addIR("items-sep")
	self.addIR("obj-prop params")
	self.addIR("obj-ini")
	tot := len(self.sSqlQueryArgs)
	i := 0
	for name, args := range self.sSqlQueryArgs {
		i++
		self.addIR("obj-prop " + name)
		self.addIR("list-ini")
		tot2 := len(args) - 1
		for i2, arg := range args {
			self.addValIR(lexer.T_VAL_INT, strconv.Itoa(arg))
			if i2 != tot2 {
				self.addIR("items-sep")
			}
		}
		self.addIR("list-end")
		if i < tot {
			self.addIR("items-sep")
		}
	}
	self.addIR("obj-end")

	self.addIR("items-sep")
	self.addIR("obj-prop stmt")
	self.addValIR(lexer.T_VAL_STR, self.sSqlQuerySql)
	self.addIR("obj-end")

	self.sSqlQueryReset()
}

func (self *Parser) sSqlQueryReset() {
	self.sSqlQueryState = sSqlQueryNone
	self.sSqlQueryStmt = ""
	self.sSqlQuerySql = ""
	self.sSqlQueryAvoidSpace = false
	self.sSqlQueryArgsLen = 0
	self.sSqlQueryArgs = nil
	self.sSqlQueryCols = nil
}

/*
{
    "cols"   : {
        "id" : {
            "source": "",
            "col": ""
        }
    },
    "from"   : [],
}
*/
