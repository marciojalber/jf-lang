package basegen

type DataGenerator interface {
	Translate([]string)
	GetData() string
}

type CodeGenerator interface {
	Translate([]string)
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
