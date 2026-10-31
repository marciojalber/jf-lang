package parse

import (
	"strings"

	"github.com/marciojalber/dml4/src/lexer"
)

type sSqlTableState uint8

const (
	sSqlTableNone sSqlTableState = iota
	sSqlTableFieldNamed
)

func (state sSqlTableState) Name() string {
	switch state {
	case sSqlTableNone:
		return "sSqlTableNone"
	case sSqlTableFieldNamed:
		return "sSqlTableFieldNamed"
	default:
		return ""
	}
}

type sSqlField struct {
	Name     string
	Type     string
	Unsigned bool
	Nullable bool
	Comment  string
}

type handlerStateSqlTable struct {
	sSqlTableState         sSqlTableState
	sSqlTableParents       int
	sSqlTableFieldName     string
	sSqlTableFieldType     string
	sSqlTableFieldUnsigned bool
	sSqlTableFieldRequired bool
	sSqlTableFieldCmt      string

	sSqlFields []sSqlField
}

func (self *Parser) handleStateSqlTable(tk lexer.Token) {
	// fmt.Println("State ", self.sSqlTableState.Name(), tk.Val)

	switch self.sSqlTableState {
	case sSqlTableNone:
		switch tk.Kind {
		case lexer.T_CLOSE_PAREN:
			self.sSqlTableState = sSqlTableNone
			self.shiftState()

		case lexer.T_IDENT, lexer.T_VAL_STR:
			self.sSqlTableFieldName = tk.Val
			self.sSqlTableState = sSqlTableFieldNamed
			tk = self.consume()
			self.sSqlTableFieldType = tk.Val
			tk = self.consume()
			if tk.Kind == lexer.T_OPEN_PAREN || tk.Kind == lexer.T_OPEN_ARGS {
				self.sSqlTableFieldType += string(tk.Val)
			loop1:
				for {
					tk = self.consume()
					switch tk.Kind {
					case lexer.T_SEP:
						self.sSqlTableFieldType += lexer.T_SEP.Pattern()
					case lexer.T_CLOSE_PAREN:
						self.sSqlTableFieldType += string(tk.Val)
						break loop1
					default:
						self.sSqlTableFieldType += string(tk.Val)
					}
				}
			}

			subState := false
		loop2:
			for {
				tk = self.consume()
				switch tk.Kind {
				case lexer.T_IDENT:
					switch strings.ToUpper(tk.Val) {
					case "UNSIGNED":
						self.sSqlTableFieldUnsigned = true
					case "NOT":
						self.sSqlTableFieldRequired = true
					case "COMMENT":
						tk = self.consume()
						self.sSqlTableFieldCmt = tk.Val
					}
				case lexer.T_SEP:
					break loop2
				case lexer.T_CLOSE_PAREN:
					subState = true
					break loop2
				}
			}

			self.sSqlFields = append(self.sSqlFields, sSqlField{
				Name:     self.sSqlTableFieldName,
				Type:     self.sSqlTableFieldType,
				Unsigned: self.sSqlTableFieldUnsigned,
				Nullable: !self.sSqlTableFieldRequired,
				Comment:  self.sSqlTableFieldCmt,
			})

			self.sSqlTableFieldName = ""
			self.sSqlTableFieldType = ""
			self.sSqlTableFieldUnsigned = false
			self.sSqlTableFieldRequired = false
			self.sSqlTableFieldCmt = ""

			if subState {
				self.sSqlTableState = sSqlTableNone
				self.shiftState()
			}
			self.sSqlTableState = sSqlTableNone
			return
		}
	}
}
