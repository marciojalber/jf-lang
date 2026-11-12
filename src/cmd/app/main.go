package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/marciojalber/dml4/src/basegen"
	"github.com/marciojalber/dml4/src/lexer"
	"github.com/marciojalber/dml4/src/parse"
	"github.com/marciojalber/dml4/src/translators/data/jsongen"
	"github.com/marciojalber/dml4/src/translators/data/yamlgen"
)

type ToGen struct {
	fname string
	gen   basegen.GenKind
}

var (
	scanner *lexer.Scanner
	debug   bool
	cli     bool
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
	fname := flag.String("fname", "", "File to parse (don't use -code param)")
	code := flag.String("code", "", "Code to parse (don't use -fname param)")
	format := flag.String("format", "", "Response format")
	_cli := flag.Bool("cli", false, "Responses will use cli styling")
	_debug := flag.Bool("debug", false, "Enable the debug mode to print tokens and IRs")

	parseFlags()
	debug = *_debug
	cli = *_cli

	validateFlags(fname, code, format)

	var scanner *lexer.Scanner
	var ok bool
	var irs []string

	if scanner, ok = tokenize(*fname, *code, aliases); !ok {
		return
	}

	if irs, ok = getAST(scanner); !ok {
		return
	}

	switch *format {

	case "json":
		transpile(irs, basegen.NewDataGen(&jsongen.DataGen{}))

	case "yml", "yaml":
		transpile(irs, basegen.NewDataGen(&yamlgen.DataGen{}))

	default:
		log.Fatalln("Target format invalid.")
	}
}

func validateFlags(fname, code, format *string) {
	*format = strings.TrimSpace(*format)
	*fname = strings.TrimSpace(*fname)
	*code = strings.TrimSpace(*code)

	if *format == "" {
		log.Fatalln("Format not infoed.")
	}

	if *fname == "" && *code == "" {
		log.Fatalln("You must provide -fname or -code.")
	}

	if *fname != "" && *code != "" {
		log.Fatalln("You must provide only -fname or -code.")
	}

	if *fname == "" {
		return
	}

	_, err := os.Stat(*fname)
	if err != nil {
		log.Fatalf("File [%s] isn't accessible.\n", *fname)
	}
}

func tokenize(fname, code string, aliases map[string]string) (*lexer.Scanner, bool) {
	scanner = lexer.NewScanner(fname, code, aliases)
	ok := scanner.Scan()

	if debug {
		scanner.DebugTokens()
	}

	if !ok {
		scanner.DebugErrors(debug || cli)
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
		parser.DebugErrors(debug || cli)
		return []string{}, false
	}

	return parser.GetResult(), true
}

func transpile(irs []string, transpiler basegen.DataGen) {
	ok := transpiler.Translate(irs)
	if !ok {
		transpiler.DebugErrors()
		return
	}

	if !debug {
		fmt.Print(transpiler.GetResult())
		return
	}

	fmt.Println()
	fmt.Println(lexer.CBlue + "FINAL CODE as " + transpiler.Format() + lexer.CNormal + ":")
	fmt.Print(transpiler.GetResult())
	fmt.Println()
}

func parseFlags() {
	flag.Usage = func() {
		msg := `
%sJF-PARSER CLI%s

%sUsage:%s
  jf-parser[.exe] (--fname FILENAME | --code CODE) --format [json|yaml|yml] [--debug 1]

%sParams:%s
  %s-fname%s  Filename to parse.
  %s-code%s   Code to parse instead.
  %s-debug%s  Debug the generated tokens, errors, files included and IRs.
  %s-cli%s    Add code for styling on CLI responses (automaticaly when debug mode is on).
`
		fmt.Printf(
			msg,

			lexer.COrange,
			lexer.CNormal,
			lexer.COrange,
			lexer.CNormal,
			lexer.COrange,
			lexer.CNormal,

			lexer.CPink,
			lexer.CNormal,
			lexer.CPink,
			lexer.CNormal,
			lexer.CPink,
			lexer.CNormal,
		)
		// flag.PrintDefaults()
	}
	flag.Parse()
}
