package basegen

import (
	"fmt"

	"github.com/marciojalber/dml4/src/lexer"
)

type GenKind uint8

const (
	GenData GenKind = iota
	GenCode
)

type CodeGenerator interface {
	Format() string
	Translate([]string) bool
	GetResult() string
	GetErrors() []string
	DebugErrors()
}

type BaseGen struct {
	code   []string
	errors []string
}

func (self *BaseGen) AddCode(code string) {
	self.code = append(self.code, code)
}

func (self *BaseGen) Code() []string {
	return self.code
}

func (self *BaseGen) AddError(err string) {
	self.errors = append(self.errors, err)
}

func (self *BaseGen) GetErrors() []string {
	return self.errors
}

func (self *BaseGen) DebugErrors() {
	if len(self.errors) == 0 {
		return
	}

	msg := lexer.CRed + "\nTRANSLATING - Errors (%d):\n" + lexer.CNormal
	msg = fmt.Sprintf(msg, len(self.errors))
	fmt.Println(msg)

	for _, err := range self.errors {
		msg := "   " + err
		fmt.Println(msg)
	}

	fmt.Println()
}
