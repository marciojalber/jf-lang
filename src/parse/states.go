package parse

import "log"

type ParserState uint8

const (
	// Basic states
	StateGlobal ParserState = iota
	StateConstDeclaring

	// Data states
	StateDataExporting
	StateDataObject
	StateDataList

	// Code states
	StateCodeStructDef
	StateCodeStructUsing
)

func (self ParserState) Name() string {
	switch self {

	// Basic states
	case StateGlobal:
		return "StateGlobal"
	case StateConstDeclaring:
		return "StateConstDeclaring"

	// Data states
	case StateDataExporting:
		return "StateDataExporting"
	case StateDataObject:
		return "StateDataObject"
	case StateDataList:
		return "StateDataList"

	// Code states
	case StateCodeStructDef:
		return "StateCodeStructDef"
	case StateCodeStructUsing:
		return "StateCodeStructUsing"
	}

	return "State unknown."
}

func (self *Parser[T]) addState(state ParserState) {
	self.stateQueue = append(self.stateQueue, state)
	self.stateCur = state
}

func (self *Parser[T]) retrieveState() {
	lastState := len(self.stateQueue)
	if lastState == 0 {
		log.Fatal("State global reached, impossible to retrive more.")
	}
	lastState--
	if lastState == 0 {
		self.stateCur = 0
	} else {
		self.stateCur = self.stateQueue[lastState]
	}
	self.stateQueue = self.stateQueue[:lastState]
}
