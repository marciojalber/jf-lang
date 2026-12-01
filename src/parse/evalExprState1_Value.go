package parse

import "github.com/marciojalber/dml4/src/lexer"

func (self *Parser) evalExprStateValue(tk lexer.Token) bool {
	switch tk.Kind {
	case lexer.T_DOT:
		self.evalState = EvalStateIndex

	case lexer.T_ACCESS:
		self.evalState = EvalStateMethod

	case lexer.T_CLOSE_PAREN:
		if self.evalPreced != 0 {
			self.evalPreced -= evalPrecedAdd
			self.evalValues, self.evalOps = self.evaluateExprCalculate(0, self.evalValues, self.evalOps)
		} else {
			return true
		}

	case lexer.T_PLUS:
		preced := PrecedSum + self.evalPreced
		self.evalValues, self.evalOps = self.evaluateExprCalculate(preced, self.evalValues, self.evalOps)
		self.evalOps = append(self.evalOps, Operator{
			Kind:   tk.Kind,
			Preced: preced,
		})
		self.evalState = EvalStateOp

	case lexer.T_MINUS:
		preced := PrecedSub + self.evalPreced
		self.evalValues, self.evalOps = self.evaluateExprCalculate(preced, self.evalValues, self.evalOps)
		self.evalOps = append(self.evalOps, Operator{
			Kind:   tk.Kind,
			Preced: preced,
		})
		self.evalState = EvalStateOp

	case lexer.T_MUL:
		preced := PrecedMul + self.evalPreced
		self.evalValues, self.evalOps = self.evaluateExprCalculate(preced, self.evalValues, self.evalOps)
		self.evalOps = append(self.evalOps, Operator{
			Kind:   tk.Kind,
			Preced: preced,
		})
		self.evalState = EvalStateOp

	case lexer.T_DIV:
		preced := PrecedDiv + self.evalPreced
		self.evalValues, self.evalOps = self.evaluateExprCalculate(preced, self.evalValues, self.evalOps)
		self.evalOps = append(self.evalOps, Operator{
			Kind:   tk.Kind,
			Preced: preced,
		})
		self.evalState = EvalStateOp

	case lexer.T_REMIND:
		preced := PrecedRem + self.evalPreced
		self.evalValues, self.evalOps = self.evaluateExprCalculate(preced, self.evalValues, self.evalOps)
		self.evalOps = append(self.evalOps, Operator{
			Kind:   tk.Kind,
			Preced: preced,
		})
		self.evalState = EvalStateOp

	case lexer.T_POW:
		preced := PrecedPow + self.evalPreced
		self.evalValues, self.evalOps = self.evaluateExprCalculate(preced, self.evalValues, self.evalOps)
		self.evalOps = append(self.evalOps, Operator{
			Kind:   tk.Kind,
			Preced: preced,
		})
		self.evalState = EvalStateOp

	default:
		self.expected("end of expression, prop/fn call or some operator")
	}

	return false
}
