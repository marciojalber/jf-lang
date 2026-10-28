package lexer

import "fmt"

type HandlerScope struct {
	scopeIndexes map[int]rune
	scopePending [][3]int
}

func (self *Scanner) scopeOpen(kind TokenKind) {
	self.scopePending = append(self.scopePending, [3]int{
		len(self.filesSource[self.fileRef].tokens),
		int(kind),
		int(kind.GetScopeCloser()),
	})
	self.scopeIndexes[len(self.filesSource[self.fileRef].tokens)] = '+'
}

func (self *Scanner) scopeClose(kind TokenKind) {
	if self.sep[0] != 0 {
		msg := "Expected some value after `%s`."
		self.errors = append(self.errors, TokenErr{
			Lin: self.sep[0],
			Col: self.sep[1],
			Msg: fmt.Sprintf(msg, T_SEP.Pattern()),
		})
	}

	len_pending := len(self.scopePending)

	if len_pending == 0 {
		msg := "No scope opened to close with `%s`."
		self.errors = append(self.errors, TokenErr{
			Lin: self.token.Lin,
			Col: self.token.Col,
			Msg: fmt.Sprintf(msg, self.token.Val),
		})
		return
	}

	last_pending := self.scopePending[len_pending-1]
	opener := TokenKind(last_pending[1]).Pattern()
	closer := TokenKind(last_pending[2])

	if closer == kind {
		self.scopePending = self.scopePending[:len_pending-1]
		self.scopeIndexes[len(self.filesSource[self.fileRef].tokens)] = '-'
		return
	}

	msg := "Closer `%s` unexpected. To close `%s`, opened at [%d:%d], was expected `%s`."
	token := self.filesSource[self.fileRef].tokens[last_pending[0]]
	self.errors = append(self.errors, TokenErr{
		Lin: self.token.Lin,
		Col: self.token.Col,
		Msg: fmt.Sprintf(msg, self.token.Val, opener, token.Lin, token.Col, closer.Pattern()),
	})
}

func (self *Scanner) captureScopeErrors() {
	if len(self.scopePending) == 0 {
		return
	}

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
