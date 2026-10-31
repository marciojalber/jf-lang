package parse

import (
	"fmt"

	"github.com/marciojalber/dml4/src/lexer"
)

type HandlerStateJfGlobal struct {
	exported [2]int
}

func (self *Parser) handleStateJfGlobal(tk lexer.Token) {
	switch tk.Kind {

	case lexer.T_EOL:
		return

	case lexer.T_EXPORT:
		if self.exported[0] != 0 {
			msg := "Data was already exported at [%d:%d]"
			msg = fmt.Sprintf(msg, self.exported[0], self.exported[1])
			self.unexpected(msg)
		}

		self.exported = [2]int{tk.Lin, tk.Col}
		self.addState(StateJfValue)

	default:
		self.expected("export")
	}
}
