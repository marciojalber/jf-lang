package jsongen

import "log"

type CodeGen struct {
	code      string
	firstItem bool
}

func (self *CodeGen) Init() {
	self.firstItem = true
}

func (self *CodeGen) GetCode() string {
	return self.code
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

func (self *CodeGen) GenMod(mod_nm string) string {
	log.Fatal("JSON don't implements modules.")
	return ""
}

func (self *CodeGen) GenConstDeclaration(symbol_nm, kind, val string) string {
	log.Fatal("JSON don't implements consts declarations.")
	return ""
}

func (self *CodeGen) GenStructDef(struct_nm string) string {
	log.Fatal("JSON don't implements struct declarations.")
	return ""
}

func (self *CodeGen) GenStructPropAdd(field_nm, type_nm string) string {
	log.Fatal("JSON don't implements struct prop declarations.")
	return ""
}

func (self *CodeGen) GenStructEnd() string {
	self.firstItem = false
	return "}"
}

func (self *CodeGen) GenStructIni(struct_nm, instance_nm string) string {
	log.Fatal("JSON don't implement struct initializations.")
	return ""
}

func (self *CodeGen) GenStructPropInfo(field_nm, val string, is_string bool) string {
	wrapper := ""
	if is_string {
		wrapper = "\""
	}

	res := ""
	if !self.firstItem {
		res = ","
	}
	res += field_nm + ":" + wrapper + val + wrapper

	self.firstItem = false
	return res
}

func (self *CodeGen) GenExport(field_nm string) string {
	self.firstItem = true
	return "{\"" + field_nm + "\":"
}
