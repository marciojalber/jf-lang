package parse

import "github.com/marciojalber/dml4/src/lexer"

func (self *Parser) evaluateExpr() (lexer.TokenKind, string) {
	tot := len(self.scanner.Tokens())
	kind := lexer.T_VAL_NIL
	val := "nil"

loop_for:
	for self.cursor < tot {
		// Get token
		tk := self.getToken()
		if tk.Ignore {
			self.cursor++
			continue
		}

		switch tk.Kind {

		case lexer.T_IDENT:
			kind, val = self.Value(tk.Val)

		case lexer.T_CLOSE_PAREN:
			break loop_for
		}

		self.cursor++
	}

	return kind, val
}
