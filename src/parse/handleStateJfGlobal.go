package parse

import (
	"fmt"

	"github.com/marciojalber/dml4/src/lexer"
)

type sJfGlobalExportation struct {
	lin int
	col int
	val string
}

type HandlerStateJfGlobal struct {
	exported sJfGlobalExportation
}

func (self *Parser) handleStateJfGlobal(tk lexer.Token) {
	switch tk.Kind {

	case lexer.T_EOL:
		return

	case lexer.T_SET:
		if self.exported.lin != 0 {
			msg := "Data was already sent with [%s] at [%d:%d]"
			msg = fmt.Sprintf(msg, self.exported.val, self.exported.lin, self.exported.col)
			self.unexpected(msg)
		}

		self.addState(StateJfSet)

	case lexer.T_EXPORT:
		if self.exported.lin != 0 {
			msg := "Data was already sent with [%s] at [%d:%d]"
			msg = fmt.Sprintf(msg, self.exported.val, self.exported.lin, self.exported.col)
			self.unexpected(msg)
		}

		self.exported = sJfGlobalExportation{
			lin: tk.Lin,
			col: tk.Col,
			val: tk.Val,
		}
		self.addState(StateJfValue)

	case lexer.T_RENDER:
		if self.exported.lin != 0 {
			msg := "Data was already sent with [%s] at [%d:%d]"
			msg = fmt.Sprintf(msg, self.exported.val, self.exported.lin, self.exported.col)
			self.unexpected(msg)
		}

		self.exported = sJfGlobalExportation{
			lin: tk.Lin,
			col: tk.Col,
			val: tk.Val,
		}
		self.addState(StateJfRender)
		self.addIR("list-ini")

	default:
		self.expected("export")
	}
}
