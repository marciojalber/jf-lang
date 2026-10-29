package parse_sql

import (
	"log"
)

type State uint8

const (
	StateGlobal State = iota
	StateTable
	StateField
	StateConstraint
)

func (state State) Name() string {
	switch state {
	case StateGlobal:
		return "StateGlobal"
	case StateTable:
		return "StateTable"
	case StateField:
		return "StateField"
	case StateConstraint:
		return "StateConstraint"
	default:
		return ""
	}
}

type stateHandler struct {
	stateStack  []State
	stateActive State
}

func (self *Parser) addState(state State) {
	self.stateStack = append(self.stateStack, state)
	self.stateActive = state
}

/*
func (self *Parser) changeState(state State) {
	tot := len(self.stateStack)
	if tot == 1 {
		tk := self.getToken()
		self.addError("Current state is the root state (global) and can't be changed.", tk.Lin, tk.Col)
		return
	}

	tot--
	self.stateActive = state
	self.stateStack[tot] = state
}
*/

func (self *Parser) subState() {
	tot := len(self.stateStack)
	if tot == 1 {
		tk := self.getToken()
		msg := "Current state is the root state (global) and can't be subtracted."
		self.addError(msg, tk.Lin, tk.Col)
		log.Fatal(msg)
		return
	}

	tot -= 1
	self.stateStack = self.stateStack[:tot]
	self.stateActive = self.stateStack[tot-1]
}
