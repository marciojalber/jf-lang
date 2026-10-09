package gogen

import (
	"encoding/json"
	"log"
	"strings"
)

type CodeGen struct {
	code []string
}

func (self *CodeGen) Init() {}

func (self *CodeGen) addLine(line string) {
	self.code = append(self.code, line)
}

func (self *CodeGen) GetCode() string {
	return strings.Join(self.code, "\n")
}

func (self *CodeGen) goType(typ string) string {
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
	self.addLine("package " + mod_nm + "\n")
}

func (self *CodeGen) GenConstDeclaration(symbol_nm, kind, val string) {
	self.addLine("const " + symbol_nm + " " + kind + " = " + val)
}

func (self *CodeGen) GenStructDef(struct_nm string) {
	self.addLine("type " + struct_nm + " struct {\n")
}

func (self *CodeGen) GenStructPropAdd(field_nm, type_nm string) {
	self.addLine("    " + field_nm + " " + self.goType(type_nm))
}

func (self *CodeGen) GenStructEnd() {
	self.addLine("}\n\n")
}

func (self *CodeGen) GenStructIni(struct_nm, instance_nm string) {
	self.addLine("var " + struct_nm + instance_nm + " = " + struct_nm + "{")
}

func (self *CodeGen) GenStructPropInfo(field_nm, val string, is_string bool) {
	if is_string {
		b, _ := json.Marshal(val)
		val = string(b)
	}

	self.addLine("    " + field_nm + ": " + val + ",")
}

func (self *CodeGen) GenExport(field_nm string) {
	log.Fatal("GO don't implements exportations.")
	self.addLine("")
}

func (self *CodeGen) GenExportEnd() {
	log.Fatal("GO don't implements end of exportations.")
	self.addLine("")
}
