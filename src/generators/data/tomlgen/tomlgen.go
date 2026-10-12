package tomlgen

import (
	"strings"

	"github.com/marciojalber/dml4/src/basegen"
)

type DataGen struct {
	basegen.BaseGen
}

func (self *DataGen) Format() string {
	return "TOML"
}

func (self *DataGen) GetResult() string {
	return "[TO IMPLEMENT]"
	// return strings.Join(self.Code(), "")
}

func (self *DataGen) Translate(irs []string) bool {
	for _, ir := range irs {
		parts := strings.Split(ir, " ")
		switch parts[0] {

		case "list-ini":
			// To implement

		case "list-end":
			// To implement

		case "obj-ini":
			// To implement

		case "obj-prop":
			// To implement

		case "obj-end":
			// To implement

		case "items-sep":
			// To implement

		case "val-push":
			// To implement

		default:
			self.AddError(ir)
		}
	}

	return true
}
