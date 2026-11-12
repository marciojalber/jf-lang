package basegen

import (
	"strconv"
	"strings"
)

type CodeInterpreter interface {
	Format() string
	ListIni(*CodeGen)
	ListEnd(*CodeGen)
	ObjIni(*CodeGen)
	ObjProp(*CodeGen, string)
	ObjEnd(*CodeGen)
	ItemsSep(*CodeGen)
	ValPushStr(*CodeGen, string)
	ValPushNil(*CodeGen)
	ValPushVal(*CodeGen, string)
}

type CodeGen struct {
	BaseGenerator
	interpreter CodeInterpreter
}

func NewCodeGen(interpreter CodeInterpreter) CodeGen {
	return CodeGen{
		interpreter: interpreter,
	}
}

func (self *CodeGen) Translate(irs []string) bool {
	for _, ir := range irs {
		parts := strings.Split(ir, " ")
		switch parts[0] {

		case "list-ini":
			self.interpreter.ListIni(self)

		case "list-end":
			self.interpreter.ListEnd(self)

		case "obj-ini":
			self.interpreter.ObjIni(self)

		case "obj-prop":
			self.interpreter.ObjProp(self, parts[1])

		case "obj-end":
			self.interpreter.ObjEnd(self)

		case "items-sep":
			self.interpreter.ItemsSep(self)

		case "val-push":
			switch parts[1] {
			case "str":
				parts = parts[2:]

				tot := len(parts)
				if tot == 0 {
					self.interpreter.ValPushStr(self, "")
					return true
				}

				b := make([]byte, 0, tot)
				for _, numstr := range parts {
					numint, _ := strconv.Atoi(numstr)
					b = append(b, byte(numint))
				}
				self.interpreter.ValPushStr(self, string(b))
			case "nil":
				self.interpreter.ValPushNil(self)
			default:
				self.interpreter.ValPushVal(self, parts[2])
			}

		default:
			self.AddError(ir)
		}
	}

	return true
}

func (self *CodeGen) Format() string {
	return self.interpreter.Format()
}
