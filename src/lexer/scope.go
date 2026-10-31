package lexer

import (
	"fmt"
)

type scopeHandler struct {
	scopeIndexes map[int]rune
	scopePending [][4]int
}

func (self *Scanner) scopeOpen(kind TokenKind) {
	self.filesSource[self.fileRef].scopePending = append(self.filesSource[self.fileRef].scopePending, [4]int{
		len(self.filesSource[self.fileRef].tokens),
		int(kind),
		int(kind.GetScopeCloser()),
		int(self.filesSource[self.fileRef].lang),
	})
	self.filesSource[self.fileRef].scopeIndexes[len(self.filesSource[self.fileRef].tokens)] = '+'
	if kind == T_INI_MODESQL {
		self.filesSource[self.fileRef].lang = LangSQL
		self.token.Kind = T_LANG_CHANGE
		self.token.Val = LangSQL.Ext()
	}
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

	if closer != kind {
		msg := "Closer `%s` unexpected. To close `%s`, opened at [%d:%d], was expected `%s`."
		token := self._tokens[self.filesSource[self.fileRef].tokens[last_pending[0]]]
		self.filesSource[self.fileRef].errors = append(self.filesSource[self.fileRef].errors, TokenErr{
			Lin: self.token.Lin,
			Col: self.token.Col,
			Msg: fmt.Sprintf(msg, self.token.Val, opener, token.Lin, token.Col, closer.Pattern()),
		})
		return
	}

	new_lang := Lang(self.filesSource[self.fileRef].scopePending[len_pending-1][3])
	if self.filesSource[self.fileRef].lang != new_lang {
		self.filesSource[self.fileRef].lang = new_lang
		self.token.Lang = new_lang
		self.token.Kind = T_LANG_CHANGE
		self.token.Val = ""
	}
	self.filesSource[self.fileRef].scopePending = self.filesSource[self.fileRef].scopePending[:len_pending-1]
	self.filesSource[self.fileRef].scopeIndexes[len(self.filesSource[self.fileRef].tokens)] = '-'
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
