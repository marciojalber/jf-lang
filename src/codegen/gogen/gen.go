package gogen

type CodeGen struct {
	stmts     []string
	codeLines []string
}

func (self *CodeGen) realType(typ string) string {
	switch typ {
	case "str":
		return "string"
	case "decimal":
		return "float64"
	}

	return "[UNKOWN TYPE " + typ + "]"
}

func (self *CodeGen) GenMod(mod_nm string) string {
	return "package " + mod_nm + "\n"
}

func (self *CodeGen) GenStructDef(struct_nm string) string {
	return "type " + struct_nm + " struct {"
}

func (self *CodeGen) GenStructPropAdd(field_nm, type_nm string) string {
	return "    " + field_nm + " " + self.realType(type_nm)
}

func (self *CodeGen) GenStructEnd() string {
	return "}\n"
}

func (self *CodeGen) GenStructIni(struct_nm, instance_nm string) string {
	return "var " + struct_nm + instance_nm + " = " + struct_nm + "{"
}

func (self *CodeGen) GenStructPropInfo(field_nm, val string, is_string bool) string {
	wrapper := ""
	if is_string {
		wrapper = "\""
	}

	return "    " + field_nm + ": " + wrapper + val + wrapper + ","
}
