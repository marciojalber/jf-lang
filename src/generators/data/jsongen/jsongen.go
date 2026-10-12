package jsongen

import (
	"strconv"
	"strings"
)

type DataGen struct {
	code []string
}

func (self *DataGen) GetData() string {
	return strings.Join(self.code, "")
}

func (self *DataGen) addCode(code string) {
	self.code = append(self.code, code)
}

func (self *DataGen) Translate(irs []string) {
	for _, ir := range irs {
		parts := strings.Split(ir, " ")
		switch parts[0] {

		case "list-ini":
			self.addCode("[")

		case "list-end":
			self.addCode("]")

		case "obj-ini":
			self.addCode("{")

		case "obj-prop":
			self.addCode("\"" + parts[1] + "\":")

		case "obj-end":
			self.addCode("}")

		case "items-sep":
			self.addCode(",")

		case "val-push":
			switch parts[1] {
			case "str":
				parts = parts[2:]
				b := make([]byte, len(parts))
				for _, numstr := range parts {
					numint, _ := strconv.Atoi(numstr)
					b = append(b, byte(numint))
				}
				self.addCode("\"" + string(b) + "\"")
			case "nil":
				self.addCode("null")
			default:
				self.addCode(parts[2])
			}

		default:
			self.addCode(ir)
		}
	}
}
