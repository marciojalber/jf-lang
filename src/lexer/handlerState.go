package lexer

type State uint8

const (
	StateGlobal State = iota
	StateCmtLine
	StateCmtMulti
	StateInclude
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
	lastStates := len(self.hStateStack) - 1
	self.hStateStack = self.hStateStack[:lastStates]
	self.hStateActive = self.hStateStack[lastStates-1]
}

func (self *Scanner) captureHandlerStateErrors() {
	for {
		len_hstates := len(self.hStateStack)
		if len_hstates == 0 {
			break
		}
		len_hstates--
		state := self.hStateStack[len_hstates]
		self.hStateStack = self.hStateStack[:len_hstates]
		switch state {

		case StateCmtMulti:
			self.errorsStateCmtMulti()

		case StateInclude:
			self.errorsStateImport()

		case StateString:
			self.errorsStateString()
		}
	}
}
