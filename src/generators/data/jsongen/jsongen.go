package jsongen

import (
	"strconv"
	"strings"

	"github.com/marciojalber/dml4/src/basegen"
)

type DataGen struct {
	basegen.BaseGen
}

func (self *DataGen) Format() string {
	return "JSON"
}

func (self *DataGen) GetResult() string {
	return strings.Join(self.Code(), "")
}

func (self *DataGen) Translate(irs []string) bool {
	for _, ir := range irs {
		parts := strings.Split(ir, " ")
		switch parts[0] {

		case "list-ini":
			self.AddCode("[")

		case "list-end":
			self.AddCode("]")

		case "obj-ini":
			self.AddCode("{")

		case "obj-prop":
			self.AddCode("\"" + parts[1] + "\":")

		case "obj-end":
			self.AddCode("}")

		case "items-sep":
			self.AddCode(",")

		case "val-push":
			switch parts[1] {
			case "str":
				parts = parts[2:]
				b := make([]byte, len(parts))
				for _, numstr := range parts {
					numint, _ := strconv.Atoi(numstr)
					b = append(b, byte(numint))
				}
				self.AddCode("\"" + string(b) + "\"")
			case "nil":
				self.AddCode("null")
			default:
				self.AddCode(parts[2])
			}

		default:
			self.AddError(ir)
		}
	}

	return true
}
