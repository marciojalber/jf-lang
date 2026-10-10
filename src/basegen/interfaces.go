package basegen

type DataGenerator interface {
	GetData() string

	GenConstDeclarate(symbol_nm, kind, val string)

	GenExportIni(field_nm string)
	GenExportEnd()

	GenObjectIni(struct_nm string)
	GenObjectAddValue(field_nm, val string, is_string bool)
	GenObjectEnd()
}

type CodeGenerator interface {
	GetCode() string

	GenMod(mod_nm string)

	GenConstDeclare(symbol_nm, kind, val string)

	GenStructDef(struct_nm string)
	GenStructAddProp(field_nm, type_nm string)
	GenStructEnd()

	GenStructIni(struct_nm, instance_nm string)
	GenStructInfoProp(field_nm, val string, is_string bool)
}
