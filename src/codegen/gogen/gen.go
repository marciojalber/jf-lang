package gogen

import "log"

type CodeGen struct {
	code string
}

func (self *CodeGen) Init() {}

func (self *CodeGen) GetCode() string {
	return self.code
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

func (self *CodeGen) GenMod(mod_nm string) string {
	return "package " + mod_nm + "\n\n"
}

func (self *CodeGen) GenConstDeclaration(symbol_nm, kind, val string) string {
	return "const " + symbol_nm + " " + kind + " = " + val + "\n"
}

func (self *CodeGen) GenStructDef(struct_nm string) string {
	return "type " + struct_nm + " struct {\n"
}

func (self *CodeGen) GenStructPropAdd(field_nm, type_nm string) string {
	return "    " + field_nm + " " + self.goType(type_nm) + "\n"
}

func (self *CodeGen) GenStructEnd() string {
	return "}\n\n"
}

func (self *CodeGen) GenStructIni(struct_nm, instance_nm string) string {
	return "var " + struct_nm + instance_nm + " = " + struct_nm + "{\n"
}

func (self *CodeGen) GenStructPropInfo(field_nm, val string, is_string bool) string {
	wrapper := ""
	if is_string {
		wrapper = "\""
	}

	return "    " + field_nm + ": " + wrapper + val + wrapper + ",\n"
}

func (self *CodeGen) GenExport(field_nm string) string {
	log.Fatal("GO don't implements exportations.")
	return ""
}
