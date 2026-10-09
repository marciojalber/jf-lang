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

type CodeGen struct {
	typeRes   uint8
	code      []string
	firstItem []bool
}

func (self *CodeGen) Init() {
}

func (self *CodeGen) addLine(line string) {
	self.code = append(self.code, line)
}

func (self *CodeGen) GetCode() string {
	if self.typeRes == typeResObj {
		return "{" + strings.Join(self.code, "") + "}"
	}

	return strings.Join(self.code, "")
}

func (self *CodeGen) jsonType(typ string) string {
	switch typ {
	case "str":
		return "string"
	case "int":
		return "int"
	case "float":
		return "float64"
	}

	return "[UNKOWN TYPE " + typ + "]"
}

func (self *CodeGen) GenMod(mod_nm string) {
	log.Fatal("JSON don't implements modules.")
}

func (self *CodeGen) GenConstDeclaration(symbol_nm, kind, val string) {
	log.Fatal("JSON don't implements consts declarations.")
}

func (self *CodeGen) GenStructDef(struct_nm string) {
	log.Fatal("JSON don't implements struct declarations.")
}

func (self *CodeGen) GenStructPropAdd(field_nm, type_nm string) {
	log.Fatal("JSON don't implements struct prop declarations.")
}

func (self *CodeGen) GenStructEnd() {
	self.firstItem = self.firstItem[:len(self.firstItem)-1]
	self.addLine("}")
}

func (self *CodeGen) GenStructIni(struct_nm, instance_nm string) {
	log.Fatal("JSON don't implement struct initializations.")
}

func (self *CodeGen) GenStructPropInfo(field_nm, val string, is_string bool) {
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

func (self *CodeGen) GenExport(field_nm string) {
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

func (self *CodeGen) GenExportEnd() {
	self.firstItem = self.firstItem[:len(self.firstItem)-1]
	self.addLine("}")
}
