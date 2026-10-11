package jsongen

import (
	"encoding/json"
	"log"
	"strings"
)

const (
	typeResNone uint8 = iota
	typeResPrimitive
	typeResArr
	typeResObj
)

type DataGen struct {
	typeRes   uint8
	code      []string
	exporting bool
	exported  bool
	firstItem []bool
}

func (self *DataGen) addCode(line string) {
	self.code = append(self.code, line)
}

func (self *DataGen) GetData() string {
	if self.typeRes == typeResObj {
		return "{" + strings.Join(self.code, "") + "}"
	}

	return strings.Join(self.code, "")
}

func (self *DataGen) GenExportIni() {
	if self.exported {
		log.Fatal("Data was already exported.")
	}

	self.exporting = true
}

func (self *DataGen) GenObjectIni() {
	code := self.GetSequentialComma() + "{"

	self.firstItem = append(self.firstItem, true)
	self.addCode(code)
}

func (self *DataGen) GenObjectAddValue(field_nm string) {
	code := self.GetSequentialComma() + "\"" + field_nm + "\":"
	self.addCode(code)
}

func (self *DataGen) GenObjectEnd() {
	self.firstItem = self.firstItem[:len(self.firstItem)-1]
	self.addCode("}")
}

func (self *DataGen) GenListIni() {
	code := self.GetSequentialComma() + "["
	self.addCode(code)
}

func (self *DataGen) GenListEnd() {
	self.addCode("]")
}

func (self *DataGen) GenAddSeparator() {
	self.addCode("")
}

func (self *DataGen) GenAddScalarValue(val string, is_string bool) {
	if is_string {
		b, _ := json.Marshal(val)
		val = string(b)
	}

	self.addCode(val)
}

//
// Auxiliar methods
//

func (self *DataGen) GetSequentialComma() string {
	res := ""
	last_item := len(self.firstItem)
	if last_item != 0 {
		if !self.firstItem[last_item-1] {
			res = ","
		}
		self.firstItem[last_item-1] = false
	}

	return res
}
