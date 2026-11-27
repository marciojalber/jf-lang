package parse

import (
	"encoding/binary"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/marciojalber/dml4/src/lexer"
)

type Value struct { // size 64
	Kind     lexer.TokenKind
	ListKind lexer.TokenKind

	ValBytes [8]byte // bool, int, float
	ValStr   string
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

func (self Value) ToString() string {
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
		return self.ValStr

	case lexer.T_VAL_INT:
		return strconv.FormatInt(int64(binary.LittleEndian.Uint64(self.ValBytes[:8])), 10)

	case lexer.T_VAL_FLOAT:
		b := binary.LittleEndian.Uint64(self.ValBytes[:8])
		f := math.Float64frombits(b)
		return strconv.FormatFloat(f, 'g', 10, 64)

	case lexer.T_VAL_LIST:
		vals := []string{}
		for _, val := range self.ValList {
			vals = append(vals, val.ToString())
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
			vals = append(vals, nm+":"+self.ValList[idx].ToString())
		}
		vals = append(vals, "}")
		fmt.Println("String MAP")
		return strings.Join(vals, "")

	default:
		return ""
	}
}

func (self *Parser) getExprValue() Value {
	tk := self.getToken()
	switch tk.Kind {

	case lexer.T_VAL_BOOL:
		var val [8]byte
		if tk.Val == "true" {
			val[0] = 1
		}
		return Value{
			Kind:     tk.Kind,
			ValBytes: val,
		}

	case lexer.T_VAL_STR:
		return Value{
			Kind:   tk.Kind,
			ValStr: tk.Val,
		}

	case lexer.T_VAL_INT:
		val, _ := strconv.ParseInt(tk.Val, 10, 64)
		var b [8]byte
		binary.LittleEndian.PutUint64(b[:], uint64(val))
		return Value{
			Kind:     tk.Kind,
			ValBytes: b,
		}

	case lexer.T_VAL_FLOAT:
		val, _ := strconv.ParseFloat(tk.Val, 64)
		var b [8]byte
		binary.LittleEndian.PutUint64(b[:], math.Float64bits(val))
		return Value{
			Kind:     tk.Kind,
			ValBytes: b,
		}

	case lexer.T_OPEN_BRACKET:
		self.cursor++
		return self.getListValue()

	case lexer.T_OPEN_CURLY:
		self.cursor++
		return self.getMapValue()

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
			case lexer.T_EOL:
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

			case lexer.T_SEP, lexer.T_EOL:
				valueProvided = false

			case lexer.T_CLOSE_BRACKET:
				return value
			}
		}

		self.cursor++
	}

	return value
}

const (
	ValMapStateNone uint8 = iota
	ValMapStateProped
	ValMapStateValued
)

func (self *Parser) getMapValue() Value {
	var state uint8
	var propName string
	value := Value{
		Kind:   lexer.T_VAL_MAP,
		ValMap: map[string]uint32{},
	}

	tot := len(self.scanner.Tokens())
	for self.cursor < tot {
		// Get token
		tk := self.getToken()
		if tk.Ignore {
			self.cursor++
			continue
		}

		switch state {
		case ValMapStateNone:
			switch tk.Kind {
			case lexer.T_EOL:
			case lexer.T_CLOSE_CURLY:
				return value
			case lexer.T_IDENT:
				propName = tk.Val
				state = ValMapStateProped
			default:
				self.expected("prop name")
			}

		case ValMapStateProped:
			switch tk.Kind {
			case lexer.T_EOL:

			case lexer.T_VAL_BOOL:
				val := self.getExprValue()
				value.ValMap[propName] = uint32(len(value.ValList))
				value.ValList = append(value.ValList, val)
				state = ValMapStateValued

			case lexer.T_VAL_STR:
				val := self.getExprValue()
				value.ValMap[propName] = uint32(len(value.ValList))
				value.ValList = append(value.ValList, val)
				state = ValMapStateValued

			case lexer.T_VAL_INT:
				val := self.getExprValue()
				value.ValMap[propName] = uint32(len(value.ValList))
				value.ValList = append(value.ValList, val)
				state = ValMapStateValued

			case lexer.T_VAL_FLOAT:
				val := self.getExprValue()
				value.ValMap[propName] = uint32(len(value.ValList))
				value.ValList = append(value.ValList, val)
				state = ValMapStateValued

			case lexer.T_OPEN_CURLY:
				self.cursor++
				val := self.getMapValue()
				value.ValMap[propName] = uint32(len(value.ValList))
				value.ValList = append(value.ValList, val)
				state = ValMapStateValued

			default:
				msg := "Type '%s' don't supported for item of array in value set."
				msg = fmt.Sprintf(msg, tk.Kind.Name())
				self.addError(msg)
			}

		case ValMapStateValued:
			switch tk.Kind {

			case lexer.T_EOL:
				state = ValMapStateNone

			case lexer.T_CLOSE_CURLY:
				return value
			}
		}
		self.cursor++
	}

	return value
}
