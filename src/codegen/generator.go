package codegen

type CodeGenerator interface {
	Init()
	GetCode() string
	GenMod(mod_nm string) string
	GenConstDeclaration(symbol_nm, kind, val string) string
	GenStructDef(struct_nm string) string
	GenStructPropAdd(field_nm, type_nm string) string
	GenStructEnd() string
	GenStructIni(struct_nm, instance_nm string) string
	GenStructPropInfo(field_nm, val string, is_string bool) string
	GenExport(field_nm string) string
}
