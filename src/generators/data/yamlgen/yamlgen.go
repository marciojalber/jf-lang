package yamlgen

import (
	"encoding/json"
	"strings"

	"github.com/marciojalber/dml4/src/basegen"
)

const ident = "  "

type DataGen struct {
	stateQueue []StateItem
}

func (self *DataGen) getIndent() string {
	return strings.Repeat(ident, self.getState().identAdded)
}

//
// Interface basegen.DataGen methods
//

func (self *DataGen) Format() string {
	return "YAML"
}

func (self *DataGen) ListIni(gen *basegen.DataGen) {
	lastState := self.getState()
	if len(self.stateQueue) != 0 {
		self.stateQueue[lastState.index].hasValue = true
		gen.AddCode("\n")
	}
	self.addState(StateList)
}

func (self *DataGen) ListEnd(gen *basegen.DataGen) {
	self.subState(gen)
}

func (self *DataGen) ObjIni(gen *basegen.DataGen) {
	lastState := self.getState()
	switch lastState.state {
	case StateObject:
		if !self.stateQueue[lastState.index].hasValue {
			self.stateQueue[lastState.index].hasValue = true
		}
		gen.AddCode("\n" + self.getIndent() + ident)
	case StateList:
		self.stateQueue[lastState.index].hasValue = true
		gen.AddCode(self.getIndent() + "- ")
	}
	self.addState(StateObject)
}

func (self *DataGen) ObjProp(gen *basegen.DataGen, name string) {
	lastState := self.getState()
	if !self.stateQueue[lastState.index].hasValue {
		gen.AddCode(name + ": ")
		return
	}

	gen.AddCode(self.getIndent() + name + ": ")
}

func (self *DataGen) ObjEnd(gen *basegen.DataGen) {
	self.subState(gen)
}

func (self *DataGen) ItemsSep(gen *basegen.DataGen) {
	// Dismiss
}

func (self *DataGen) ListEmpty(gen *basegen.DataGen) {
	code := ""
	lastState := self.getState()
	switch lastState.state {
	case StateObject:
		self.stateQueue[lastState.index].hasValue = true
	case StateList:
		self.stateQueue[lastState.index].hasValue = true
		code += self.getIndent() + "- "
	}

	gen.AddCode(code + "[]\n")
}

func (self *DataGen) ObjEmpty(gen *basegen.DataGen) {
	code := ""
	lastState := self.getState()
	switch lastState.state {
	case StateObject:
		self.stateQueue[lastState.index].hasValue = true
	case StateList:
		self.stateQueue[lastState.index].hasValue = true
		code += self.getIndent() + "- "
	}

	gen.AddCode(code + "{}\n")
}

func (self *DataGen) ValPushStr(gen *basegen.DataGen, val string) {
	code := ""
	lastState := self.getState()
	switch lastState.state {
	case StateObject:
		self.stateQueue[lastState.index].hasValue = true
	case StateList:
		self.stateQueue[lastState.index].hasValue = true
		code += self.getIndent() + "- "
	}

	b, _ := json.Marshal(val)
	gen.AddCode(string(b) + "\n")
}

func (self *DataGen) ValPushNil(gen *basegen.DataGen) {
	code := ""
	lastState := self.getState()
	switch lastState.state {
	case StateObject:
		self.stateQueue[lastState.index].hasValue = true
	case StateList:
		self.stateQueue[lastState.index].hasValue = true
		code += self.getIndent() + "- "
	}

	gen.AddCode(code + "null\n")
}

func (self *DataGen) ValPushVal(gen *basegen.DataGen, val string) {
	code := ""
	lastState := self.getState()
	switch lastState.state {
	case StateObject:
		self.stateQueue[lastState.index].hasValue = true
	case StateList:
		self.stateQueue[lastState.index].hasValue = true
		code += self.getIndent() + "- "
	}

	gen.AddCode(code + val + "\n")
}
