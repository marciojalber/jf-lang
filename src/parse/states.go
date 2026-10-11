package parse

import (
	"log"
)

type ParserState uint8

const (
	// Basic states
	StateNone ParserState = iota
	StateGlobal
	StateConstDeclaring

	// Data states
	StateDataObject
	StateDataObjVal
	StateDataObjEnd

	StateDataList
	StateDataListEnd

	// Code states
	StateCodeStructDef
	StateCodeStructUsing
)

func (self ParserState) Name() string {
	switch self {

	// Basic states
	case StateNone:
		return "StateNone"
	case StateGlobal:
		return "StateGlobal"
	case StateConstDeclaring:
		return "StateConstDeclaring"

	// Data states
	case StateDataObject:
		return "StateDataObject"
	case StateDataObjVal:
		return "StateDataObjVal"
	case StateDataObjEnd:
		return "StateDataObjEnd"
	case StateDataList:
		return "StateDataList"
	case StateDataListEnd:
		return "StateDataListEnd"

	// Code states
	case StateCodeStructDef:
		return "StateCodeStructDef"
	case StateCodeStructUsing:
		return "StateCodeStructUsing"
	}

	return "State unknown."
}

func (self *Parser) addState(state ParserState) {
	self.stateQueue = append(self.stateQueue, state)
	self.stateCur = state
}

func (self *Parser) changeState(state ParserState) {
	len_states := len(self.stateQueue)
	if len_states == 0 {
		log.Fatal("No state in the queue to change.")
	}

	self.stateQueue[len_states-1] = state
	self.stateCur = state
}

func (self *Parser) retrieveState() {
	lastState := len(self.stateQueue)
	if lastState == 0 {
		log.Fatal("State global reached, impossible to retrive more.")
	}
	lastState--
	if lastState == 0 {
		self.stateCur = StateGlobal
	} else {
		self.stateCur = self.stateQueue[lastState]
	}
	self.stateQueue = self.stateQueue[:lastState]
}
