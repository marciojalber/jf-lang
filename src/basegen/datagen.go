package basegen

import (
	"strconv"
	"strings"
)

type DataInterpreter interface {
	Format() string
	ListIni(*DataGen)
	ListEnd(*DataGen)
	ObjIni(*DataGen)
	ObjProp(*DataGen, string)
	ObjEnd(*DataGen)
	ItemsSep(*DataGen)
	ListEmpty(*DataGen)
	ObjEmpty(*DataGen)
	ValPushStr(*DataGen, string)
	ValPushNil(*DataGen)
	ValPushVal(*DataGen, string)
}

type DataGen struct {
	BaseGenerator
	interpreter DataInterpreter
}

func NewDataGen(interpreter DataInterpreter) DataGen {
	return DataGen{
		interpreter: interpreter,
	}
}

func (self *DataGen) Translate(irs []string) bool {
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

		case "list-empty":
			self.interpreter.ListEmpty(self)

		case "obj-empty":
			self.interpreter.ObjEmpty(self)

		case "val-push":
			switch parts[1] {
			case "str":
				parts = parts[2:]

				tot := len(parts)
				if tot == 0 {
					self.interpreter.ValPushStr(self, "")
					continue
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
				self.interpreter.ValPushVal(self, parts[1])
			}

		default:
			self.AddError(ir)
		}
	}

	return true
}

func (self *DataGen) Format() string {
	return self.interpreter.Format()
}
