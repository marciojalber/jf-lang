package yamlgen

import (
	"strings"

	"github.com/marciojalber/dml4/src/basegen"
)

type DataGen struct {
	stateQueue         []StateItem
	firstItemObjInList bool
}

func (self *DataGen) getIndent() string {
	return strings.Repeat("  ", self.getState().identAdded)
}

func (self *DataGen) ListIni(gen *basegen.DataGen) {
	if len(self.stateQueue) != 0 {
		gen.AddCode("\n")
	}
	self.addState(StateList)
}

//
// Interface basegen.DataGen methods
//

func (self *DataGen) Format() string {
	return "YAML"
}

func (self *DataGen) ListEnd(gen *basegen.DataGen) {
	self.subState(gen)
}

func (self *DataGen) ObjIni(gen *basegen.DataGen) {
	self.firstItemObjInList = false
	if self.getState().state == StateList {
		gen.AddCode(self.getIndent() + "- ")
		self.firstItemObjInList = true
	}
	self.addState(StateObject)
}

func (self *DataGen) ObjProp(gen *basegen.DataGen, name string) {
	if self.firstItemObjInList {
		self.firstItemObjInList = false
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

func (self *DataGen) ValPushStr(gen *basegen.DataGen, val string) {
	code := ""
	if self.getState().state == StateList {
		code += self.getIndent() + "- "
	}

	gen.AddCode(code + "\"" + val + "\"\n")
}

func (self *DataGen) ValPushNil(gen *basegen.DataGen) {
	code := ""
	if self.getState().state == StateList {
		code += self.getIndent() + "- "
	}

	gen.AddCode(code + "null\n")
}

func (self *DataGen) ValPushVal(gen *basegen.DataGen, val string) {
	code := ""
	if self.getState().state == StateList {
		code += self.getIndent() + "- "
	}

	gen.AddCode(code + val + "\n")
}
