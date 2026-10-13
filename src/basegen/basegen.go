package basegen

import (
	"fmt"
	"strings"

	"github.com/marciojalber/dml4/src/lexer"
)

type GenKind uint8

const (
	GenData GenKind = iota
	GenCode
)

type Generator interface {
	Format() string
	Translate([]string) bool
	GetResult() string
	GetErrors() []string
	DebugErrors()
}

type BaseGenerator struct {
	code   []string
	errors []string
}

func (self *BaseGenerator) AddCode(code string) {
	self.code = append(self.code, code)
}

func (self *BaseGenerator) Code() []string {
	return self.code
}

func (self *BaseGenerator) AddError(err string) {
	self.errors = append(self.errors, err)
}

func (self *BaseGenerator) GetErrors() []string {
	return self.errors
}

func (self *BaseGenerator) DebugErrors() {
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

func (self *BaseGenerator) GetResult() string {
	return strings.Join(self.code, "")
}
