package parse

import (
	"log"

	"github.com/marciojalber/dml4/src/lexer"
)

type DataHandlerGlobal struct {
	exported [2]int
	StateHandlerBasic
}

func (self *DataHandlerGlobal) parse() {
	tk := self.parser.getToken()

	switch tk.Kind {

	case lexer.T_EOL:
		return

	case lexer.T_EXPORT:
		if self.exported[0] != 0 {
			msg := "[%d:%d] Data was already exported at [%d:%d]"
			log.Fatalf(msg, tk.Lin, tk.Col, self.exported[0], self.exported[1])
		}

		self.exported = [2]int{tk.Lin, tk.Col}
		self.parser.addHandler(&DataHandlerValue{})

	default:
		self.expected("export")
	}
}
