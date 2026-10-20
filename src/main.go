package main

import (
	"fmt"

	"github.com/marciojalber/dml4/src/basegen"
	"github.com/marciojalber/dml4/src/generators/code/gogen"
	"github.com/marciojalber/dml4/src/generators/data/inigen"
	"github.com/marciojalber/dml4/src/generators/data/jsongen"
	"github.com/marciojalber/dml4/src/generators/data/tomlgen"
	"github.com/marciojalber/dml4/src/generators/data/yamlgen"
	"github.com/marciojalber/dml4/src/lexer"
	"github.com/marciojalber/dml4/src/parse"
)

type ToGen struct {
	fname string
	gen   basegen.GenKind
}

var (
	scanner *lexer.Scanner
)

func main() {
	aliases := map[string]string{
		"texto":   "str",
		"inteiro": "int",
		"decimal": "float",

		"definir":   "def",
		"modulo":    "mod",
		"estrutura": "struct",
		"exportar":  "export",
	}

	// Go
	targets := []ToGen{
		{fname: "examples/curso_modulo.4dml", gen: basegen.GenData},
		// {fname: "game/levels.4dml", gen: basegen.GenCode},
	}

	for _, item := range targets {
		doParse(item.fname, item.gen, aliases)
	}
}

func doParse(fname string, gen basegen.GenKind, aliases map[string]string) {
	// SCAN
	scanner = lexer.NewScanner(fname, aliases)
	ok := scanner.Scan()
	scanner.DebugTokens()

	if !ok {
		scanner.DebugErrors()
		return
	}

	// PARSE
	parser := parse.NewParser(*scanner, basegen.GenData)
	ok = parser.Parse()
	parser.DebugIRs()

	if !ok {
		parser.DebugErrors()
		return
	}

	// TRANSLATE
	irs := parser.GetResult()

	switch gen {

	case basegen.GenData:
		translators := []basegen.DataGen{
			basegen.NewDataGen(&jsongen.DataGen{}),
			basegen.NewDataGen(&yamlgen.DataGen{}),
			basegen.NewDataGen(&inigen.DataGen{}),
			basegen.NewDataGen(&tomlgen.DataGen{}),
		}

		for _, translator := range translators {
			ok := translator.Translate(irs)
			if !ok {
				parser.DebugErrors()
				continue
			}

			fmt.Println()
			fmt.Println(lexer.CBlue + "FINAL CODE as " + translator.Format() + lexer.CNormal + ":")
			fmt.Println(translator.GetResult())
			fmt.Println()
		}

	case basegen.GenCode:
		translators := []basegen.Generator{&gogen.CodeGen{}}

		for _, translator := range translators {
			ok := translator.Translate(irs)
			if !ok {
				parser.DebugErrors()
				continue
			}

			fmt.Println()
			fmt.Println(lexer.CBlue + "FINAL CODE as " + translator.Format() + lexer.CNormal + ":")
			fmt.Println(translator.GetResult())
			fmt.Println()
		}
	}
}
