package jsongen

import (
	"encoding/json"

	"github.com/marciojalber/dml4/src/basegen"
)

type DataGen struct {
	basegen.DataGen
}

//
// Interface basegen.DataGen methods
//

func (self *DataGen) Format() string {
	return "JSON"
}

func (self *DataGen) ListIni(gen *basegen.DataGen) {
	gen.AddCode("[")
}

func (self *DataGen) ListEnd(gen *basegen.DataGen) {
	gen.AddCode("]")
}

func (self *DataGen) ObjIni(gen *basegen.DataGen) {
	gen.AddCode("{")
}

func (self *DataGen) ObjProp(gen *basegen.DataGen, name string) {
	gen.AddCode("\"" + name + "\":")
}

func (self *DataGen) ObjEnd(gen *basegen.DataGen) {
	gen.AddCode("}")
}

func (self *DataGen) ItemsSep(gen *basegen.DataGen) {
	gen.AddCode(",")
}

func (self *DataGen) ListEmpty(gen *basegen.DataGen) {
	gen.AddCode("[]")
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
