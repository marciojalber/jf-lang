package parse

import (
	"fmt"

	"github.com/marciojalber/dml4/src/basegen"
	"github.com/marciojalber/dml4/src/lexer"
)

type Parser struct {
	cursor  int
	scanner lexer.Scanner
	length  int

	HandlerState

	HandlerStateJfGlobal
	handlerStateJfObject
	handlerStateJfList

	handlerStateJfRender

	handlerStateSqlGlobal
	handlerStateSqlTable

	irs    []string
	errors []lexer.TokenErr
}

func NewParser(scanner lexer.Scanner, kind basegen.GenKind) *Parser {
	parser := Parser{
		scanner: scanner,
		length:  scanner.Length(),
	}

	parser.addState(StateJfGlobal)
	return &parser
}

func (self *Parser) Parse() bool {
	tot := len(self.scanner.Tokens())
	for self.cursor < tot {
		// Get token
		tk := self.getToken()
		if tk.Ignore {
			self.cursor++
			continue
		}

		// Change lang
		if tk.Kind == lexer.T_LANG_CHANGE {
			switch tk.Val {

			case "sql":
				self.addIR("obj-ini")
				self.addState(StateSqlGlobal)

			case "":
				self.sSqlHasValue = false
				self.addIR("obj-end")
				self.shiftState()

				switch self.hStateActive {
				case StateJfObject:
					self.sObjectStack[self.sObjectLen-1].state = 2
				case StateJfList:
					self.sListStack[self.sListLen-1].state = 0
				}
			}

			self.consume()
			continue
		}

		// Process token
		switch self.hStateActive {

		// JF
		case StateJfGlobal:
			self.handleStateJfGlobal(tk)

		case StateJfValue:
			self.handleStateJfValue(tk)

		case StateJfList:
			self.handleStateJfList(tk)

		case StateJfObject:
			self.handleStateJfObject(tk)

		// JF RENDER
		case StateJfRender:
			self.handleStateJfRender(tk)

		// SQL
		case StateSqlGlobal:
			self.handleStateSqlGlobal(tk)

		case StateSqlTable:
			self.handleStateSqlTable(tk)

		case StateSqlConstr:
			self.handleStateSqlConstr(tk)
		}
		self.cursor++
	}

	return len(self.errors) == 0
}

func (self *Parser) getToken() lexer.Token {
	return self.scanner.GetToken(self.cursor)
}

func (self *Parser) addError(msg string) {
	tk := self.getToken()
	self.errors = append(self.errors, lexer.TokenErr{
		Lin: tk.Lin,
		Col: tk.Col,
		Msg: msg,
	})
}

func (self *Parser) unexpected(msg string) {
	mainMsg := fmt.Sprintf("Wasn't expected %s", self.getToken().Val)
	if msg != "" {
		mainMsg += ". " + msg
	}

	self.addError(mainMsg)
}

func (self *Parser) expected(msg string) {
	self.unexpected("Expected " + msg + " instead.")
}

func (self *Parser) consume() lexer.Token {
	for {
		self.cursor++
		if self.cursor >= self.length {
			break
		}

		if self.getToken().Ignore {
			continue
		}

		return self.getToken()
	}

	return lexer.Token{}
}

func (self *Parser) addIR(ir string) {
	self.irs = append(self.irs, ir)
}

func (self *Parser) GetResult() []string {
	return self.irs
}
