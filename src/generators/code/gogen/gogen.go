package gogen

import (
	"encoding/json"
	"strings"
)

type CodeGen struct {
	code []string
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

func (self *CodeGen) addLine(line string) {
	self.code = append(self.code, line)
}

//
// IMPLEMENTATION OF CodeGenerator
//

func (self *CodeGen) GetCode() string {
	return strings.Join(self.code, "\n")
}

func (self *CodeGen) GenMod(mod_nm string) {
	self.addLine("package " + mod_nm + "\n")
}

func (self *CodeGen) GenConstDeclare(symbol_nm, kind, val string) {
	self.addLine("const " + symbol_nm + " " + kind + " = " + val)
}

func (self *CodeGen) GenStructDef(struct_nm string) {
	self.addLine("type " + struct_nm + " struct {\n")
}

func (self *CodeGen) GenStructAddProp(field_nm, type_nm string) {
	self.addLine("    " + field_nm + " " + self.goType(type_nm))
}

func (self *CodeGen) GenStructEnd() {
	self.addLine("}\n\n")
}

func (self *CodeGen) GenStructIni(struct_nm, instance_nm string) {
	self.addLine("var " + struct_nm + instance_nm + " = " + struct_nm + "{")
}

func (self *CodeGen) GenStructInfoProp(field_nm, val string, is_string bool) {
	if is_string {
		b, _ := json.Marshal(val)
		val = string(b)
	}

	self.addLine("    " + field_nm + ": " + val + ",")
}
