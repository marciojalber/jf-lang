package gogen

import (
	"encoding/json"
	"strings"

	"github.com/marciojalber/dml4/src/basegen"
)

type CodeGen struct {
	basegen.BaseGen
}

func (self *CodeGen) Format() string {
	return "Go"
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

//
// IMPLEMENTATION OF CodeGenerator
//

func (self *CodeGen) GetResult() string {
	return strings.Join(self.Code(), "\n")
}

func (self *CodeGen) Translate(code []string) bool {
	return false
}

func (self *CodeGen) GenMod(mod_nm string) {
	self.AddCode("package " + mod_nm + "\n")
}

func (self *CodeGen) GenConstDeclare(symbol_nm, kind, val string) {
	self.AddCode("const " + symbol_nm + " " + kind + " = " + val)
}

func (self *CodeGen) GenStructDef(struct_nm string) {
	self.AddCode("type " + struct_nm + " struct {\n")
}

func (self *CodeGen) GenStructAddProp(field_nm, type_nm string) {
	self.AddCode("    " + field_nm + " " + self.goType(type_nm))
}

func (self *CodeGen) GenStructEnd() {
	self.AddCode("}\n\n")
}

func (self *CodeGen) GenStructIni(struct_nm, instance_nm string) {
	self.AddCode("var " + struct_nm + instance_nm + " = " + struct_nm + "{")
}

func (self *CodeGen) GenStructInfoProp(field_nm, val string, is_string bool) {
	if is_string {
		b, _ := json.Marshal(val)
		val = string(b)
	}

	self.AddCode("    " + field_nm + ": " + val + ",")
}
