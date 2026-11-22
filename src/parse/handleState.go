package parse

type State uint8

const (
	StateJfGlobal State = iota
	StateJfSet
	StateJfValue
	StateJfObject
	StateJfList

	StateJfRender

	StateSqlGlobal
	StateSqlTable
	StateSqlQuery
	// StateSqlDelete
	// StateSqlUpdate
	// StateSqlSelect
)

func (state State) Name() string {
	switch state {

	// JF
	case StateJfGlobal:
		return "StateJfGlobal"

	case StateJfSet:
		return "StateJfSetval"

	case StateJfValue:
		return "StateJfValue"

	case StateJfObject:
		return "StateJfObject"

	case StateJfList:
		return "StateJfList"

	// JF RENDER
	case StateJfRender:
		return "StateJfRender"

	// SQL
	case StateSqlGlobal:
		return "StateSqlGlobal"

	case StateSqlTable:
		return "StateSqlTable"

	case StateSqlQuery:
		return "StateSqlQuery"

	default:
		return ""
	}
}

type HandlerState struct {
	hStateStack  []State
	hStateActive State
}

func (self *Parser) addState(state State) {
	self.hStateActive = state
	self.hStateStack = append(self.hStateStack, state)
}

func (self *Parser) changeState(state State) {
	self.hStateActive = state
	self.hStateStack[len(self.hStateStack)-1] = state
}

func (self *Parser) shiftState() {
	lastState := len(self.hStateStack)
	if lastState == 1 {
		self.addError("No parser in the stack to subtract.")
		return
	}
	lastState--
	self.hStateStack = self.hStateStack[:lastState]
	self.hStateActive = self.hStateStack[lastState-1]
}
