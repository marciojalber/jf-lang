package parse_sql

import (
	"github.com/marciojalber/dml4/src/lexer"
)

type sTableState uint8

const (
	sTableNone sTableState = iota
	sTableFieldNamed
)

func (state sTableState) Name() string {
	switch state {
	case sTableNone:
		return "sTableNone"
	case sTableFieldNamed:
		return "sTableFieldNamed"
	default:
		return ""
	}
}

type Field struct {
	Name    string
	Type    string
	Comment string
}

type handlerStateTable struct {
	sTableState     sTableState
	sTableParents   int
	sTableFieldName string
	sTableFieldType string
	sTableFieldCmt  string

	fields []Field
}

func (self *Parser) handleStateTable(tk lexer.Token) {
	// fmt.Println("State ", self.sTableState.Name(), tk.Val)

	switch self.sTableState {
	case sTableNone:
		switch tk.Kind {
		case lexer.T_CLOSE_PAREN:
			self.sTableState = sTableNone
			self.subState()

		case lexer.T_IDENT, lexer.T_VAL_STR:
			self.sTableFieldName = tk.Val
			self.sTableState = sTableFieldNamed
			tk = self.consume()
			self.sTableFieldType = tk.Val
			tk = self.consume()
			if tk.Kind == lexer.T_OPEN_PAREN || tk.Kind == lexer.T_OPEN_ARGS {
				self.sTableFieldType += string(tk.Val)
			loop1:
				for {
					tk = self.consume()
					switch tk.Kind {
					case lexer.T_SEP:
						self.sTableFieldType += lexer.T_SEP.Pattern()
					case lexer.T_CLOSE_PAREN:
						self.sTableFieldType += string(tk.Val)
						break loop1
					default:
						self.sTableFieldType += string(tk.Val)
					}
				}
			}

			subState := false
		loop2:
			for {
				tk = self.consume()
				switch tk.Kind {
				case lexer.T_IDENT:
					if tk.Val == "COMMENT" {
						tk = self.consume()
						self.sTableFieldCmt = tk.Val
					}
				case lexer.T_SEP:
					break loop2
				case lexer.T_CLOSE_PAREN:
					subState = true
					break loop2
				}
			}

			self.fields = append(self.fields, Field{
				Name:    self.sTableFieldName,
				Type:    self.sTableFieldType,
				Comment: self.sTableFieldCmt,
			})

			self.sTableFieldName = ""
			self.sTableFieldType = ""
			self.sTableFieldCmt = ""

			if subState {
				self.sTableState = sTableNone
				self.subState()
			}
			self.sTableState = sTableNone
			return
		}
	}
}
