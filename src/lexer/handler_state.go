package lexer

type State uint8

const (
	StateGlobal State = iota
	StateCmtLine
	StateCmtMulti
	StateImport
	StateString
)

type HandlerState struct {
	hStateStack  []State
	hStateActive State
}

func (self *HandlerState) addState(state State) {
	self.hStateActive = state
	self.hStateStack = append(self.hStateStack, state)
}

func (self *HandlerState) shiftState() {
	last_states := len(self.hStateStack) - 1
	self.hStateStack = self.hStateStack[:last_states]
	self.hStateActive = self.hStateStack[last_states-1]
}
