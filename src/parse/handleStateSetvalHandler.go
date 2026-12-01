package parse

import (
	"fmt"

	"github.com/marciojalber/dml4/src/lexer"
)

type sJfSetState uint8

const (
	sJfSetNone sJfSetState = iota
	sJfSetNamed
	sJfSetList
	sJfSetListValued
)

type handlerStateJfSet struct { // size 128
	values map[string]Value

	storeBytes []byte
	storeInt   []int64
	storeFloat []float64
	storeStr   []string

	storeListBytes [][]byte
	storeListInt   [][]int64
	storeListFloat [][]float64
	storeListStr   [][]string
	storeMap       []map[string]Value

	sJfSetState    sJfSetState
	sJfSetGroup    bool
	sJfSetName     string
	sJfSetListInst Value
}

func (self *Parser) handleStateJfSet(tk lexer.Token) {
	if tk.Kind == lexer.T_EOL {
		return
	}

	switch self.sJfSetState {

	// Begining
	case sJfSetNone:
		switch tk.Kind {

		case lexer.T_OPEN_PAREN:
			if self.sJfSetGroup {
				self.expected("value identifier")
			}
			self.sJfSetGroup = true

		case lexer.T_CLOSE_PAREN:
			self.sJfSetGroup = false
			self.shiftState()

		case lexer.T_IDENT:
			self.sJfSetName = tk.Val
			self.sJfSetState = sJfSetNamed

		default:
			fmt.Println("Here", self.sJfSetGroup, tk.Kind.Name())
			self.expected("value identifier or (")
			return
		}

	// Waiting value
	case sJfSetNamed:
		switch tk.Kind {
		case lexer.T_VAL_BOOL,
			lexer.T_VAL_STR,
			lexer.T_VAL_INT,
			lexer.T_VAL_FLOAT,
			lexer.T_OPEN_BRACKET,
			lexer.T_OPEN_CURLY:
		default:
			msg := fmt.Sprintf("Type '%s' don't supported for value set.", tk.Kind.GetValName())
			self.addError(msg)
		}

		self.values[self.sJfSetName] = self.getExprValue()
		self.sJfSetState = sJfSetNone

		if !self.sJfSetGroup {
			self.shiftState()
		}
	}
}
