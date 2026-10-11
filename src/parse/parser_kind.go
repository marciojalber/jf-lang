package parse

type ParserKind uint8

const (
	DataParser ParserKind = iota
	CodeParser
)

func (self ParserKind) Name() string {
	switch self {
	case DataParser:
		return "DataParser"
	case CodeParser:
		return "CodeParser"
	default:
		return ""
	}
}
