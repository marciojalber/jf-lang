package parse

import (
	"encoding/binary"
	"fmt"
	"strconv"
	"strings"

	"github.com/marciojalber/dml4/src/lexer"
)

type sJfSetState uint8

const (
	sJfSetNone sJfSetState = iota
	sJfSetNamed
	sJfSetList
	sJfSetListValued
)

type handlerStateJfSet struct { // size 128
	values map[string]Value

	sJfSetState    sJfSetState
	sJfSetName     string
	sJfSetListInst Value
}

type Value struct { // size 64
	Kind     lexer.TokenKind
	ListKind lexer.TokenKind
	Extra    uint32

	ValBytes []byte // bool, string, int, float
	ValList  []Value
	ValMap   map[string]uint32
}

func (self Value) IsScalar() bool {
	switch self.Kind {
	case lexer.T_VAL_BOOL,
		lexer.T_VAL_FLOAT,
		lexer.T_VAL_INT,
		lexer.T_VAL_NIL,
		lexer.T_VAL_STR:
		return true
	default:
		return false
	}
}

func (self Value) String() string {
	switch self.Kind {

	case lexer.T_VAL_NIL:
		return "nil"

	case lexer.T_VAL_BOOL:
		val := self.ValBytes[0]
		if val == 1 {
			return "true"
		}
		return "false"

	case lexer.T_VAL_STR:
		return string(self.ValBytes[:self.Extra])

	case lexer.T_VAL_INT:
		return strconv.FormatInt(int64(binary.LittleEndian.Uint64(self.ValBytes[:8])), 10)

	case lexer.T_VAL_FLOAT:
		return strconv.FormatFloat(float64(binary.LittleEndian.Uint64(self.ValBytes[:8])), 'g', 10, 64)

	case lexer.T_VAL_LIST:
		vals := []string{}
		for _, val := range self.ValList {
			vals = append(vals, val.String())
		}
		return strings.Join(vals, ", ")

	case lexer.T_VAL_MAP:
		vals := []string{"map{"}
		hasValue := false
		for nm, idx := range self.ValMap {
			if hasValue {
				vals = append(vals, ", ")
			}
			hasValue = true
			vals = append(vals, nm+":"+self.ValList[idx].String())
		}
		vals = append(vals, "}")
		fmt.Println("String MAP")
		return strings.Join(vals, "")

	default:
		return ""
	}
}

func (self *Parser) handleStateJfSet(tk lexer.Token) {
	switch self.sJfSetState {

	// Begining
	case sJfSetNone:
		if tk.Kind == lexer.T_IDENT {
			self.sJfSetName = tk.Val
			self.sJfSetState = sJfSetNamed
		} else {
			self.expected("value identifier")
			return
		}

	// Waiting value
	case sJfSetNamed:
		switch tk.Kind {
		case lexer.T_VAL_BOOL,
			lexer.T_VAL_STR,
			lexer.T_VAL_INT,
			lexer.T_VAL_FLOAT,
			lexer.T_OPEN_BRACKET:
		default:
			msg := fmt.Sprintf("Type '%s' don't supported for value set.", tk.Kind.GetValName())
			self.addError(msg)
		}

		self.values[self.sJfSetName] = self.getExprValue()
		self.jfSetShiftState()
	}
}

func (self *Parser) getExprValue() Value {
	tk := self.getToken()
	switch tk.Kind {

	case lexer.T_VAL_BOOL:
		var val byte
		if tk.Val == "true" {
			val = 1
		}
		return Value{
			Kind:     tk.Kind,
			ValBytes: []byte{val},
		}

	case lexer.T_VAL_STR:
		val := []byte(tk.Val)
		return Value{
			Kind:     tk.Kind,
			Extra:    uint32(len(val)),
			ValBytes: val,
		}

	case lexer.T_VAL_INT:
		val, _ := strconv.ParseInt(tk.Val, 10, 64)
		var b [8]byte
		binary.LittleEndian.PutUint64(b[:], uint64(val))
		return Value{
			Kind:     tk.Kind,
			ValBytes: b[:],
		}

	case lexer.T_VAL_FLOAT:
		val, _ := strconv.ParseFloat(tk.Val, 64)
		var b [8]byte
		binary.LittleEndian.PutUint64(b[:], uint64(val))
		return Value{
			Kind:     tk.Kind,
			ValBytes: b[:],
		}

	case lexer.T_OPEN_BRACKET:
		self.cursor++
		return self.getListValue()

	default:
		return Value{Kind: lexer.T_VAL_NIL}
	}
}

func (self *Parser) getListValue() Value {
	valueProvided := false
	value := Value{
		Kind: lexer.T_VAL_LIST,
	}

	tot := len(self.scanner.Tokens())
	for self.cursor < tot {
		// Get token
		tk := self.getToken()
		if tk.Ignore {
			self.cursor++
			continue
		}

		if !valueProvided {
			switch tk.Kind {
			case lexer.T_VAL_BOOL,
				lexer.T_VAL_STR,
				lexer.T_VAL_INT,
				lexer.T_VAL_FLOAT:

				if value.ListKind == 0 {
					value.ListKind = tk.Kind
				} else if value.ListKind != tk.Kind {
					msg := "Type [%s] different of first item type [%s]."
					msg = fmt.Sprintf(msg, tk.Kind.Name(), self.sJfSetListInst.ListKind.Name())
					self.addError(msg)
				}
			}

			switch tk.Kind {
			case lexer.T_CLOSE_BRACKET:
				return value

			case lexer.T_VAL_BOOL:
				val := self.getExprValue()
				value.ValList = append(value.ValList, val)
				valueProvided = true

			case lexer.T_VAL_STR:
				val := self.getExprValue()
				value.ValList = append(value.ValList, val)
				valueProvided = true

			case lexer.T_VAL_INT:
				val := self.getExprValue()
				value.ValList = append(value.ValList, val)
				valueProvided = true

			case lexer.T_VAL_FLOAT:
				val := self.getExprValue()
				value.ValList = append(value.ValList, val)
				valueProvided = true

			default:
				msg := "Type '%s' don't supported for item of array in value set."
				msg = fmt.Sprintf(msg, tk.Kind.Name())
				self.addError(msg)
			}

			// LIST waiting value
		} else {
			switch tk.Kind {

			case lexer.T_SEP:
				valueProvided = false

			case lexer.T_CLOSE_BRACKET:
				return value
			}
		}

		self.cursor++
	}

	return value
}

func (self *Parser) jfSetShiftState() {
	self.sJfSetState = sJfSetNone
	self.shiftState()
}
