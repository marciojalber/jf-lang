package luagen

import "github.com/marciojalber/dml4/src/basegen"

type State uint8

const (
	StateGlobal State = iota
	StateObject
	StateList
)

func (s State) Name() string {
	switch s {

	case StateGlobal:
		return "StateGlobal"

	case StateObject:
		return "StateObject"

	case StateList:
		return "StateList"

	default:
		return ""
	}
}

type StateItem struct {
	state      State
	identAdded int
	hasValue   bool
	index      int
}

func (self *DataGen) addState(state State) {
	self.stateQueue = append(self.stateQueue, StateItem{
		state:      state,
		identAdded: len(self.stateQueue) + 1,
		index:      len(self.stateQueue),
	})
}

func (self *DataGen) subState(gen *basegen.DataGen) {
	tot := len(self.stateQueue)
	if tot == 0 {
		gen.AddError("Last state don't allow subtraction.")
		return
	}

	self.stateQueue = self.stateQueue[:tot-1]
}

func (self *DataGen) getState() StateItem {
	tot := len(self.stateQueue)
	if tot == 0 {
		return StateItem{
			state:      StateGlobal,
			identAdded: 0,
		}
	}

	return self.stateQueue[tot-1]
}
