package parse_sql

import (
	"fmt"
	"strings"

	"github.com/marciojalber/dml4/src/lexer"
)

type Parser struct {
	cursor  int
	scanner lexer.Scanner

	stateHandler
	handlerStateGlobal
	handlerStateTable

	irs    []string
	errors []lexer.TokenErr
}

func NewParser(scanner lexer.Scanner) *Parser {
	parser := &Parser{
		scanner: scanner,
		stateStack: []State{
			StateGlobal,
		},
		stateActive: StateGlobal,
	}

	return parser
}

func (self *Parser) Parse() bool {
	tot := len(self.scanner.Tokens())
	for self.cursor < tot {
		tk := self.scanner.Tokens()[self.cursor]
		if tk.Ignore {
			self.cursor++
			continue
		}

		switch self.stateActive {
		case StateGlobal:
			self.handleStateGlobal(tk)
		case StateTable:
			self.handleStateTable(tk)
		case StateConstraint:
			self.handleStateConstraint(tk)
		}
		self.cursor++
	}

	self.addIR("obj-ini")
	self.addIR("obj-prop tables")
	if len(self.tables) == 0 {
		self.addIR("obj-empty")
	} else {
		self.addIR("obj-ini")
		for iTb, table := range self.tables {
			self.addIR("obj-prop " + table.name)
			self.addIR("obj-ini")
			if table.comment != "" {
				self.addIR("obj-prop Comment")
				self.addIR("val-push str " + strings.Trim(fmt.Sprint([]byte(table.comment)), "[]"))
				self.addIR("items-sep")
			}
			self.addIR("obj-prop Fields")
			if len(table.fields) == 0 {
				self.addIR("obj-empty")
			} else {
				self.addIR("obj-ini")
				for iField, field := range table.fields {
					self.addIR("obj-prop " + field.Name)
					self.addIR("obj-ini")
					self.addIR("obj-prop Type")
					self.addIR("val-push str " + strings.Trim(fmt.Sprint([]byte(field.Type)), "[]"))
					if field.Nullable {
						self.addIR("items-sep")
						self.addIR("obj-prop nullable")
						self.addIR("val-push bool true")
					}
					if field.Unsigned {
						self.addIR("items-sep")
						self.addIR("obj-prop unsigned")
						self.addIR("val-push bool true")
					}
					if field.Comment != "" {
						self.addIR("items-sep")
						self.addIR("obj-prop Comment")
						self.addIR("val-push str " + strings.Trim(fmt.Sprint([]byte(field.Comment)), "[]"))
					}
					self.addIR("obj-end")

					if iField+1 != len(table.fields) {
						self.addIR("items-sep")
					}
				}
				self.addIR("obj-end")
			}
			self.addIR("obj-end")
			if iTb+1 != len(self.tables) {
				self.addIR("items-sep")
			}
		}
		self.addIR("obj-end")
	}
	self.addIR("obj-end")
	return len(self.errors) == 0
}

func (self *Parser) addError(msg string, lin, col int) {
	self.errors = append(self.errors, lexer.TokenErr{
		Lin: lin,
		Col: col,
		Msg: msg,
	})
}

func (self *Parser) getToken() lexer.Token {
	return self.scanner.Tokens()[self.cursor]
}

func (self *Parser) consume() lexer.Token {
	for {
		self.cursor++
		if self.cursor >= len(self.scanner.Tokens()) {
			break
		}

		if self.scanner.Tokens()[self.cursor].Ignore {
			continue
		}

		return self.scanner.Tokens()[self.cursor]
	}

	return lexer.Token{}
}

func (self *Parser) addIR(ir string) {
	self.irs = append(self.irs, ir)
}

func (self *Parser) GetResult() []string {
	return self.irs
}
