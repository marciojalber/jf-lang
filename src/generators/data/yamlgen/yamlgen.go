package yamlgen

import (
	"strconv"
	"strings"

	"github.com/marciojalber/dml4/src/basegen"
)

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
}

type DataGen struct {
	basegen.BaseGen
	stateQueue         []StateItem
	firstItemObjInList bool
}

func (self *DataGen) Format() string {
	return "YAML"
}

func (self *DataGen) GetResult() string {
	return strings.Join(self.Code(), "")
}

func (self *DataGen) Translate(irs []string) bool {
	for _, ir := range irs {
		parts := strings.Split(ir, " ")
		switch parts[0] {

		case "list-ini":
			if len(self.stateQueue) != 0 {
				self.AddCode("\n")
			}
			self.addState(StateList)

		case "list-end":
			self.subState()

		case "obj-ini":
			self.firstItemObjInList = false
			if self.getState().state == StateList {
				self.AddCode(self.getIndent() + "- ")
				self.firstItemObjInList = true
			}
			self.addState(StateObject)

		case "obj-prop":
			if self.firstItemObjInList {
				self.firstItemObjInList = false
				self.AddCode(parts[1] + ": ")
				continue
			}
			self.AddCode(self.getIndent() + parts[1] + ": ")

		case "obj-end":
			self.subState()

		case "items-sep":
			// Dismiss

		case "val-push":
			code := ""
			if self.getState().state == StateList {
				code += self.getIndent() + "- "
			}

			switch parts[1] {
			case "str":
				parts = parts[2:]
				b := make([]byte, len(parts))
				for _, numstr := range parts {
					numint, _ := strconv.Atoi(numstr)
					b = append(b, byte(numint))
				}
				self.AddCode(code + "\"" + string(b) + "\"")
			case "nil":
				self.AddCode(code + "null")
			default:
				self.AddCode(code + parts[2])
			}
			self.AddCode("\n")

		default:
			self.AddError("No method implemented for: " + ir)
		}
	}

	return true
}

func (self *DataGen) addState(state State) {
	self.stateQueue = append(self.stateQueue, StateItem{
		state:      state,
		identAdded: len(self.stateQueue),
	})
}

func (self *DataGen) subState() {
	tot := len(self.stateQueue)
	if tot == 0 {
		self.AddError("Last state don't allow subtraction.")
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

func (self *DataGen) getIndent() string {
	return strings.Repeat("  ", self.getState().identAdded)
}
