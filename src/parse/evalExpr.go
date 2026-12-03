package parse

import (
	"github.com/marciojalber/dml4/src/lexer"
)

const evalPrecedAdd = 10

type evalHandler struct {
	evalState  EvalState
	evalPreced uint8
	evalValues []Value
	evalOps    []Operator
	activeMaps uint8
}

type EvalState uint8

const (
	EvalStateNone EvalState = iota
	EvalStateValue
	EvalStateIndex
	EvalStateMethod
	EvalStateOp
)

const (
	PrecedSum uint8 = 0
	PrecedSub uint8 = 0

	PrecedMul uint8 = 1
	PrecedDiv uint8 = 1
	PrecedRem uint8 = 1
	PrecedPow uint8 = 1

	PrecedComp uint8 = 2

	PrecedNeg uint8 = 3
)

type Operator struct {
	Kind   lexer.TokenKind
	Preced uint8
}

func (self *Parser) evalExpr() (lexer.TokenKind, string) {
	tot := len(self.scanner.Tokens())
	kind := lexer.T_VAL_NIL
	valRes := "nil"
	self.cursor++
	stack := [9]uint32{
		uint32(len(self.storeBytes)),
		uint32(len(self.storeInt)),
		uint32(len(self.storeFloat)),
		uint32(len(self.storeStr)),
		uint32(len(self.storeListBytes)),
		uint32(len(self.storeListInt)),
		uint32(len(self.storeListFloat)),
		uint32(len(self.storeListStr)),
		uint32(len(self.storeMap)),
	}

	self.evalValues = []Value{}
	self.evalOps = []Operator{}

loop_for:
	for self.cursor < tot {
		tk := self.getToken()
		if tk.Ignore {
			self.cursor++
			continue
		}

		switch self.evalState {
		case EvalStateNone:
			if self.evalExprStateNone(tk) {
				break loop_for
			}

		case EvalStateValue:
			if self.evalExprStateValue(tk) {
				break loop_for
			}

		case EvalStateIndex:
			if self.evalExprStateIndex(tk) {
				break loop_for
			}

		case EvalStateMethod:
			self.evalExprStateMethod(tk)

		case EvalStateOp:
			if self.evalExprStateOp(tk) {
				break loop_for
			}
		}

		self.cursor++
	}

	self.evalValues, _ = self.evaluateExprCalculate(0, self.evalValues, self.evalOps)

	if len(self.evalValues) != 0 && self.evalValues[0].Kind != 0 {
		kind = self.evalValues[0].Kind
		valRes = self.ToString(self.evalValues[0])
	}

	self.storeBytes = self.storeBytes[:stack[0]]
	self.storeInt = self.storeInt[:stack[1]]
	self.storeFloat = self.storeFloat[:stack[2]]
	self.storeStr = self.storeStr[:stack[3]]
	self.storeListBytes = self.storeListBytes[:stack[4]]
	self.storeListInt = self.storeListInt[:stack[5]]
	self.storeListFloat = self.storeListFloat[:stack[6]]
	self.storeListStr = self.storeListStr[:stack[7]]
	self.storeMap = self.storeMap[:stack[8]]

	self.evalState = EvalStateNone
	return kind, valRes
}
