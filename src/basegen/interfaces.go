package basegen

type DataGenerator interface {
	GetData() string

	GenExportIni()

	GenObjectIni()
	GenObjectAddValue(field_nm string)
	GenObjectEnd()

	GenListIni()
	GenListEnd()

	GenAddSeparator()
	GenAddScalarValue(val string, is_string bool)
}

type CodeGenerator interface {
	GetCode() string

	GenMod(mod_nm string)

	// GenConstDeclare(symbol_nm, kind, val string)

	GenStructDef(struct_nm string)
	GenStructAddProp(field_nm, type_nm string)
	GenStructEnd()

	GenStructIni(struct_nm, instance_nm string)
	GenStructInfoProp(field_nm, val string, is_string bool)
}

type GeneratorType interface {
	*DataGenerator | *CodeGenerator
}
