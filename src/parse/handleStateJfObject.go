package parse

import (
	"fmt"

	"github.com/marciojalber/dml4/src/lexer"
)

type StateJfObjectInstance struct {
	state    uint8
	hasValue bool
}

type handlerStateJfObject struct {
	sObjectStack []StateJfObjectInstance
	sObjectLen   int
}

func (self *Parser) changeStateJfObject() {
	self.changeState(StateJfObject)
	self.sObjectStack = append(self.sObjectStack, StateJfObjectInstance{})
	self.sObjectLen++
}

func (self *Parser) handleStateJfObject(tk lexer.Token) {
	switch self.sObjectStack[self.sObjectLen-1].state {

	// Object initialized
	case 0:
		if tk.Kind == lexer.T_EOL {
			return
		}

		self.sObjectStack[self.sObjectLen-1].state = 1

		switch tk.Kind {
		case lexer.T_CLOSE_CURLY:
			if self.sObjectStack[self.sObjectLen-1].hasValue {
				self.addIR("obj-end")
			} else {
				tot_tks := len(self.irs)
				self.irs[tot_tks-1] = "obj-empty"
			}
			self.sObjectLen--
			self.sObjectStack = self.sObjectStack[:self.sObjectLen]
			self.shiftState()

		case lexer.T_IDENT:
			if self.sObjectStack[self.sObjectLen-1].hasValue {
				self.addIR("items-sep")
			}
			self.sObjectStack[self.sObjectLen-1].hasValue = true

			self.addIR("obj-prop " + tk.Val)

		default:
			self.expected("some prop name or }")
		}
		return

	// Prop added
	case 1:
		self.sObjectStack[self.sObjectLen-1].state = 2

		switch tk.Kind {
		case lexer.T_OPEN_CURLY,
			lexer.T_OPEN_BRACKET,
			lexer.T_VAL_BOOL,
			lexer.T_VAL_FLOAT,
			lexer.T_VAL_INT,
			lexer.T_VAL_NIL,
			lexer.T_VAL_STR:

			fmt.Println("obj-val", tk.Val)
			self.addState(StateJfValue)
			self.handleStateJfValue(tk)

		default:
			self.expected("some value")
		}

	// Value added
	case 2:
		self.sObjectStack[self.sObjectLen-1].state = 0

		switch tk.Kind {
		case lexer.T_CLOSE_CURLY:
			self.addIR("obj-end")
			self.sObjectLen--
			self.sObjectStack = self.sObjectStack[:self.sObjectLen]
			self.shiftState()

		case lexer.T_EOL,
			lexer.T_SEP:

		default:
			self.expected(", or }")
		}
	}
}
