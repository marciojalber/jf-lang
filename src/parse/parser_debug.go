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

func (self *Parser) DebugErrors() {
	if len(self.errors) == 0 {
		return
	}

	msg := lexer.CRed + "\nPARSING %s - Errors (%d):\n\n" + lexer.CNormal
	msg = fmt.Sprintf(msg, self.scanner.Filename(), len(self.errors))

	for _, err := range self.errors {
		msg2 := "   %d:%d - %s\n"
		msg += fmt.Sprintf(msg2, err.Lin, err.Col, err.Msg)
	}

	fmt.Println(msg)
	os.Exit(1)
}
