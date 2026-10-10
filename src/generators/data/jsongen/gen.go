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
	firstItem []bool
}

func (self *DataGen) addLine(line string) {
	self.code = append(self.code, line)
}

func (self *DataGen) GetData() string {
	if self.typeRes == typeResObj {
		return "{" + strings.Join(self.code, "") + "}"
	}

	return strings.Join(self.code, "")
}

func (self *DataGen) GenConstDeclarate(symbol_nm, kind, val string) {
	log.Fatal("JSON don't implements consts declarations.")
}

func (self *DataGen) GenExportIni(field_nm string) {
	if self.typeRes == typeResNone {
		self.typeRes = typeResObj
		self.firstItem = append(self.firstItem, true)
	}

	if self.typeRes != typeResObj {
		log.Fatal("The return was already defined and isn't an object.")
	}

	res := ""
	last_item := len(self.firstItem) - 1
	if !self.firstItem[last_item] {
		res = ","
	}
	res += "\"" + field_nm + "\":{"

	self.firstItem[last_item] = false
	self.firstItem = append(self.firstItem, true)
	self.addLine(res)
}

func (self *DataGen) GenExportEnd() {
	self.firstItem = self.firstItem[:len(self.firstItem)-1]
	self.addLine("}")
}

func (self *DataGen) GenObjectIni(struct_nm string) {
	log.Fatal("JSON Object initialization didn't implemented yet.")
}

func (self *DataGen) GenObjectAddValue(field_nm, val string, is_string bool) {
	if is_string {
		b, _ := json.Marshal(val)
		val = string(b)
	}

	res := ""
	last_item := len(self.firstItem) - 1
	if !self.firstItem[last_item] {
		res = ","
	}
	res += field_nm + ":" + val

	self.firstItem[last_item] = false
	self.addLine(res)
}

func (self *DataGen) GenObjectEnd() {
	self.firstItem = self.firstItem[:len(self.firstItem)-1]
	self.addLine("}")
}
