package parse

import "log"

type ParserState uint8

const (
	StateGlobal ParserState = iota
	StateStructDef
	StateStructUse
	StateExporting
)

func (self ParserState) Name() string {
	switch self {
	case StateGlobal:
		return "StateGlobal"
	case StateStructDef:
		return "StateStructDef"
	case StateStructUse:
		return "StateStructUse"
	}
	return "State unknown."
}

func (self *Parser) addState(state ParserState) {
	self.stateQueue = append(self.stateQueue, state)
	self.stateCur = state
}

func (self *Parser) retrieveState() {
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
