package main

import (
	"fmt"
	"os"

	"github.com/marciojalber/dml4/src/basegen"
	"github.com/marciojalber/dml4/src/generators/data/jsongen"
	"github.com/marciojalber/dml4/src/generators/data/yamlgen"
	"github.com/marciojalber/dml4/src/lexer"
	"github.com/marciojalber/dml4/src/parse"
	"github.com/marciojalber/dml4/src/parse_sql"
)

type ToGen struct {
	fname string
	gen   basegen.GenKind
}

var (
	scanner *lexer.Scanner
	debug   bool
	aliases = map[string]string{
		"sim":     "true",
		"nao":     "false",
		"texto":   "str",
		"inteiro": "int",
		"decimal": "float",
		"vazio":   "nil",

		"definir":   "def",
		"modulo":    "mod",
		"estrutura": "struct",
		"exportar":  "export",
	}
)

func main() {
	switch len(os.Args) {
	case 1:
		fmt.Println("File to parse not infoed.")
		os.Exit(1)
	case 2:
		fmt.Println("Targed format not infoed.")
		os.Exit(1)
	}

	fname := os.Args[1]
	_, err := os.Stat(fname)
	if err != nil {
		fmt.Println("File [" + fname + "] isn't accessible.")
		os.Exit(1)
	}

	debug = len(os.Args) >= 4

	var scanner *lexer.Scanner
	var ok bool
	var irs []string

	if scanner, ok = tokenize(fname, aliases); !ok {
		return
	}

	switch os.Args[2] {

	case "sql2json":
		if irs, ok = getASTFromSQL(scanner); !ok {
			return
		}

	default:
		if irs, ok = getAST(scanner); !ok {
			return
		}
	}

	switch os.Args[2] {

	case "json", "sql2json":
		interpretData(irs, basegen.NewDataGen(&jsongen.DataGen{}), debug)

	case "yml", "yaml":
		interpretData(irs, basegen.NewDataGen(&yamlgen.DataGen{}), debug)

		/*
			case "go":
				interpretCode(irs, basegen.NewCodeGen(&gogen.CodeGen{}))
		*/

	default:
		fmt.Println("Target format invalid.")
		os.Exit(1)
	}
}

func tokenize(fname string, aliases map[string]string) (*lexer.Scanner, bool) {
	scanner = lexer.NewScanner(fname, aliases)
	ok := scanner.Scan()

	if debug {
		scanner.DebugTokens()
	}

	if !ok {
		scanner.DebugErrors()
		return nil, false
	}

	return scanner, true
}

func getAST(scanner *lexer.Scanner) ([]string, bool) {
	parser := parse.NewParser(*scanner, basegen.GenData)
	ok := parser.Parse()
	if debug {
		parser.DebugIRs()
	}

	if !ok {
		parser.DebugErrors()
		return []string{}, false
	}

	return parser.GetResult(), true
}

func getASTFromSQL(scanner *lexer.Scanner) ([]string, bool) {
	parser := parse_sql.NewParser(*scanner)
	ok := parser.Parse()
	if debug {
		parser.DebugIRs()
	}

	if !ok {
		parser.DebugErrors()
		return []string{}, false
	}

	return parser.GetResult(), true
}

/*
func interpretCode(irs []string, translator basegen.CodeGen, debug bool) {
	ok := translator.Translate(irs)
	if !ok {
		translator.DebugErrors()
		return
	}

	if !debug {
		fmt.Print(translator.GetResult())
		return
	}

	fmt.Println()
	fmt.Println(lexer.CBlue + "FINAL CODE as " + translator.Format() + lexer.CNormal + ":")
	fmt.Print(translator.GetResult())
	fmt.Println()
}
*/

func interpretData(irs []string, translator basegen.DataGen, debug bool) {
	ok := translator.Translate(irs)
	if !ok {
		translator.DebugErrors()
		return
	}

	if !debug {
		fmt.Print(translator.GetResult())
		return
	}

	fmt.Println()
	fmt.Println(lexer.CBlue + "FINAL CODE as " + translator.Format() + lexer.CNormal + ":")
	fmt.Print(translator.GetResult())
	fmt.Println()
}
