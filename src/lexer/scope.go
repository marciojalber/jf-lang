package lexer

import "fmt"

func (self *Scanner) captureScopeErrors() {
	if len(self.scopePending) != 0 {
		for _, val := range self.scopePending {
			tk := self.filesSource[self.fileRef].tokens[val[0]]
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
