package parse

import (
	"fmt"
	"strings"

	"github.com/marciojalber/dml4/src/basegen"
	"github.com/marciojalber/dml4/src/lexer"
)

type Parser struct {
	cursor  int
	scanner lexer.Scanner
	length  int
	files   []string

	handlerState
	evalHandler

	handlerStateJfGlobal
	handlerStateJfSet
	handlerStateJfObject
	handlerStateJfList

	handlerStateJfRender

	handlerStateSqlGlobal
	handlerStateSqlTable
	handlerStateSqlQuery

	irs      []string
	errors   [][]lexer.TokenErr
	hasError bool
}

func NewParser(scanner lexer.Scanner, kind basegen.GenKind) *Parser {
	parser := Parser{
		scanner: scanner,
		length:  scanner.Length(),
		files:   scanner.Files(),
		values:  map[string]Value{},
	}

	parser.errors = make([][]lexer.TokenErr, len(parser.files))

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
				self.addIR("list-ini")
				self.addState(StateSqlGlobal)

			case "":
				self.sSqlHasValue = false
				self.addIR("list-end")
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

		case StateJfSet:
			self.handleStateJfSet(tk)

		case StateJfVal:
			self.handleStateJfVal(tk)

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

		case StateSqlQuery:
			self.handleStateSqlQuery(tk)
		}
		self.cursor++
	}

	return !self.hasError
}

func (self *Parser) getNextToken() lexer.Token {
	tot := len(self.scanner.Tokens())
	cursor := self.cursor + 1

	for self.cursor < tot {
		tk := self.scanner.GetToken(cursor)
		if tk.Ignore {
			cursor++
			continue
		}

		return tk
	}

	return lexer.Token{}
}

func (self *Parser) getToken() lexer.Token {
	return self.scanner.GetToken(self.cursor)
}

func (self *Parser) addError(msg string) {
	self.hasError = true
	tk := self.getToken()
	self.errors[tk.FileIdx] = append(self.errors[tk.FileIdx], lexer.TokenErr{
		Lin: tk.Lin,
		Col: tk.Col,
		Msg: msg,
	})
}

func (self *Parser) unexpected(msg string) {
	val := strings.ReplaceAll(self.getToken().Val, "\r", "")
	if len(val) > 30 {
		val = val[:28] + "..."
	}
	val = strings.ReplaceAll(val, "\n", "↵")

	mainMsg := fmt.Sprintf("Wasn't expected %s", val)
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
