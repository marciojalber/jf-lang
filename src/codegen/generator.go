package codegen

type CodeGenerator interface {
	Init()
	GetCode() string

	GenMod(mod_nm string)
	GenConstDeclaration(symbol_nm, kind, val string)
	GenStructDef(struct_nm string)
	GenStructPropAdd(field_nm, type_nm string)
	GenStructEnd()
	GenStructIni(struct_nm, instance_nm string)
	GenStructPropInfo(field_nm, val string, is_string bool)
	GenExport(field_nm string)
	GenExportEnd()
}
