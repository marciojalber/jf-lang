package lexer

import "fmt"

func (self *Scanner) scopeOpen(kind TokenKind) {
	self.filesSource[self.fileRef].scopePending = append(self.filesSource[self.fileRef].scopePending, [3]int{
		len(self.filesSource[self.fileRef].tokens),
		int(kind),
		int(kind.GetScopeCloser()),
	})
	self.filesSource[self.fileRef].scopeIndexes[len(self.filesSource[self.fileRef].tokens)] = '+'
}

func (self *Scanner) scopeClose(kind TokenKind) {
	if self.sep[0] != 0 {
		msg := "Expected some value after `%s`."
		self.filesSource[self.fileRef].errors = append(self.filesSource[self.fileRef].errors, TokenErr{
			Lin: self.sep[0],
			Col: self.sep[1],
			Msg: fmt.Sprintf(msg, T_SEP.Pattern()),
		})
	}

	len_pending := len(self.filesSource[self.fileRef].scopePending)

	if len_pending == 0 {
		msg := "No scope opened to close with `%s`."
		self.filesSource[self.fileRef].errors = append(self.filesSource[self.fileRef].errors, TokenErr{
			Lin: self.token.Lin,
			Col: self.token.Col,
			Msg: fmt.Sprintf(msg, self.token.Val),
		})
		return
	}

	last_pending := self.filesSource[self.fileRef].scopePending[len_pending-1]
	opener := TokenKind(last_pending[1]).Pattern()
	closer := TokenKind(last_pending[2])

	if closer == kind {
		self.filesSource[self.fileRef].scopePending = self.filesSource[self.fileRef].scopePending[:len_pending-1]
		self.filesSource[self.fileRef].scopeIndexes[len(self.filesSource[self.fileRef].tokens)] = '-'
		return
	}

	msg := "Closer `%s` unexpected. To close `%s`, opened at [%d:%d], was expected `%s`."
	token := self._tokens[self.filesSource[self.fileRef].tokens[last_pending[0]]]
	self.filesSource[self.fileRef].errors = append(self.filesSource[self.fileRef].errors, TokenErr{
		Lin: self.token.Lin,
		Col: self.token.Col,
		Msg: fmt.Sprintf(msg, self.token.Val, opener, token.Lin, token.Col, closer.Pattern()),
	})
}

func (self *Scanner) captureScopeErrors() {
	source := self.filesSource[self.fileRef]
	if len(source.scopePending) == 0 {
		return
	}

	for _, val := range source.scopePending {
		tk := self._tokens[source.tokens[val[0]]]
		msg := "Scope opened and not closed. To close `%s` use `%s`."
		opener := TokenKind(val[1]).Pattern()
		closer := TokenKind(val[2]).Pattern()
		msg = fmt.Sprintf(msg, opener, closer)
		self.addError(tk.Lin, tk.Col, msg)
	}
}
