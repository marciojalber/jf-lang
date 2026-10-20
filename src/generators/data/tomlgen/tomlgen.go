package tomlgen

import (
	"github.com/marciojalber/dml4/src/basegen"
)

type DataGen struct {
	basegen.DataGen
}

//
// Interface basegen.DataGen methods
//

func (self *DataGen) Format() string {
	return "TOML"
}

func (self *DataGen) ListIni(gen *basegen.DataGen) {
	// To implement
}

func (self *DataGen) ListEnd(gen *basegen.DataGen) {
	// To implement
}

func (self *DataGen) ObjIni(gen *basegen.DataGen) {
	// To implement
}

func (self *DataGen) ObjProp(gen *basegen.DataGen, name string) {
	// To implement
}

func (self *DataGen) ObjEnd(gen *basegen.DataGen) {
	// To implement
}

func (self *DataGen) ItemsSep(gen *basegen.DataGen) {
	// To implement
}

func (self *DataGen) ListEmpty(gen *basegen.DataGen) {
	// To implement
}

func (self *DataGen) ObjEmpty(gen *basegen.DataGen) {
	// To implement
}

func (self *DataGen) ValPushStr(gen *basegen.DataGen, val string) {
	// To implement
}

func (self *DataGen) ValPushNil(gen *basegen.DataGen) {
	// To implement
}

func (self *DataGen) ValPushVal(gen *basegen.DataGen, val string) {
	// To implement
}
