package lexer

import "fmt"

func (self *TokenHandler) captureScopeErrors() {
	if len(self.scopePending) != 0 {
		for _, val := range self.scopePending {
			tk := self.tokens[val[0]]
			msg := "Scope opened and not closed. To close `%s` use `%s`."
			opener := TokenKind(val[1]).Pattern()
			closer := TokenKind(val[2]).Pattern()
			msg = fmt.Sprintf(msg, opener, closer)
			self.errors = append(self.errors, TokenErr{
				Lin: tk.Lin,
				Col: tk.Col,
				Msg: msg,
			})
		}
	}
}
