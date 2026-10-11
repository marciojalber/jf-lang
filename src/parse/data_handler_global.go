package parse

import (
	"log"

	"github.com/marciojalber/dml4/src/lexer"
)

type DataHandlerGlobal struct {
	exported bool
	StateHandlerBasic
}

func (self DataHandlerGlobal) parse() {
	if self.exported {
		log.Fatal("Data was already exported.")
	}

	tk := self.parser.getToken()

	switch tk.Kind {

	case lexer.T_EOL:

	case lexer.T_EXPORT:
		self.exported = true
		self.parser.addIR("start exporting")
		self.parser.addHandler(&DataHandlerValue{})

	default:
		log.Fatalf("Wasn't expected %s.", tk.Kind.Name())
	}
}
