package luagen

import (
	"encoding/json"
	"strings"

	"github.com/marciojalber/dml4/src/basegen"
)

const ident = "    "

type DataGen struct {
	basegen.DataGen
	stateQueue []StateItem
}

func (self *DataGen) getIndent() string {
	return strings.Repeat(ident, self.getState().identAdded)
}

//
// Interface basegen.DataGen methods
//

func (self *DataGen) Format() string {
	return "LUA"
}

func (self *DataGen) ListIni(gen *basegen.DataGen) {
	gen.AddCode(self.getIndent() + "{")
	self.addState(StateList)
	gen.AddCode("\n" + self.getIndent())
}

func (self *DataGen) ListEnd(gen *basegen.DataGen) {
	self.subState(gen)
	gen.AddCode("\n")
	gen.AddCode("}")
}

func (self *DataGen) ObjIni(gen *basegen.DataGen) {
	gen.AddCode("{")
	gen.AddCode("\n")
	self.addState(StateObject)
}

func (self *DataGen) ObjProp(gen *basegen.DataGen, name string) {
	gen.AddCode(self.getIndent() + name + " = ")
}

func (self *DataGen) ObjEnd(gen *basegen.DataGen) {
	self.subState(gen)
	gen.AddCode("\n")
	gen.AddCode(self.getIndent() + "}")
}

func (self *DataGen) ItemsSep(gen *basegen.DataGen) {
	gen.AddCode(",")
	gen.AddCode("\n")
}

func (self *DataGen) ListEmpty(gen *basegen.DataGen) {
	gen.AddCode("{}")
}

func (self *DataGen) ObjEmpty(gen *basegen.DataGen) {
	gen.AddCode("{}")
}

func (self *DataGen) ValPushStr(gen *basegen.DataGen, val string) {
	b, _ := json.Marshal(val)
	gen.AddCode(string(b))
}

func (self *DataGen) ValPushNil(gen *basegen.DataGen) {
	gen.AddCode("null")
}

func (self *DataGen) ValPushVal(gen *basegen.DataGen, val string) {
	gen.AddCode(val)
}
