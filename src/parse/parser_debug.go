package parse

import (
	"fmt"
	"os"

	"github.com/marciojalber/dml4/src/lexer"
)

func (self *Parser) DebugIRs() {
	header := lexer.CBlue + "PARSING %s:" + lexer.CNormal
	header = fmt.Sprintf(header, self.scanner.Filename())
	fmt.Println()
	fmt.Println(header)
	fmt.Println()

	/*
		fmt.Println(lexer.SUnder + "CONSTANTS" + lexer.CNormal + ":\n")
		fmt.Println(self.Consts)
		fmt.Println()
	*/

	fmt.Println(lexer.SUnder + "IRS" + lexer.CNormal + ":")
	for _, ir := range self.irs {
		fmt.Println("    " + ir)
	}
	fmt.Println()
}

func (self *Parser) DebugErrors(cli bool) {
	if !self.hasError {
		return
	}

	var msg string
	var hasError bool
	for i, errors := range self.errors {
		if len(errors) == 0 {
			continue
		}

		hasError = true
		msg2 := "\nPARSING %s - Errors (%d):\n\n"
		if cli {
			msg2 = lexer.CRed + msg2 + lexer.CNormal
		}
		msg += fmt.Sprintf(msg2, self.files[i], len(self.errors))

		for _, err := range errors {
			msg2 := "   %d:%d - %s\n"
			msg += fmt.Sprintf(msg2, err.Lin, err.Col, err.Msg)
		}
	}

	if !hasError {
		return
	}

	fmt.Println(msg)
	os.Exit(1)
}
