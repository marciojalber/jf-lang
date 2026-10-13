package basegen

import (
	"fmt"
	"strconv"
	"strings"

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

func (self *BaseGen) Translate(irs []string) bool {
	for _, ir := range irs {
		parts := strings.Split(ir, " ")
		switch parts[0] {

		case "list-ini":
			self.ListIni()

		case "list-end":
			self.ListEnd()

		case "obj-ini":
			self.ObjIni()

		case "obj-prop":
			self.ObjProp(parts[1])

		case "obj-end":
			self.ObjEnd()

		case "items-sep":
			self.ItemsSep()

		case "val-push":
			switch parts[1] {
			case "str":
				parts = parts[2:]
				b := make([]byte, len(parts))
				for _, numstr := range parts {
					numint, _ := strconv.Atoi(numstr)
					b = append(b, byte(numint))
				}
				self.ValPushStr(string(b))
			case "nil":
				self.ValPushNil()
			default:
				self.ValPushOther(parts[2])
			}

		default:
			self.AddError(ir)
		}
	}

	return true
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

func (self *BaseGen) ListIni() {
	self.AddError("Method 'ListIni' not implemented.")
}

func (self *BaseGen) ListEnd() {
	self.AddError("Method 'ListEnd' not implemented.")
}

func (self *BaseGen) ObjIni() {
	self.AddError("Method 'ObjIni' not implemented.")
}

func (self *BaseGen) ObjProp(prop_nm string) {
	self.AddError("Method 'ObjProp' not implemented.")
}

func (self *BaseGen) ObjEnd() {
	self.AddError("Method 'ObjEnd' not implemented.")
}

func (self *BaseGen) ItemsSep() {
	self.AddError("Method 'ItemsSep' not implemented.")
}

func (self *BaseGen) ValPush(parts []string) {
	self.AddError("Method 'ValPush' not implemented.")
}

func (self *BaseGen) ValPushStr(text string) {
	self.AddError("Method 'ValPushStr' not implemented.")
}

func (self *BaseGen) ValPushNil() {
	self.AddError("Method 'ValPushNil' not implemented.")
}

func (self *BaseGen) ValPushOther(val string) {
	self.AddError("Method 'ValPushOther' not implemented.")
}
