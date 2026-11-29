package parse

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/marciojalber/dml4/src/lexer"
)

type Value struct {
	Kind lexer.TokenKind
	Pos  uint32
}

func (self Value) IsScalar() bool {
	switch self.Kind {
	case lexer.T_VAL_NIL,
		lexer.T_VAL_BOOL,
		lexer.T_VAL_STR,
		lexer.T_VAL_INT,
		lexer.T_VAL_FLOAT:
		return true
	default:
		return false
	}
}

func (self *Parser) ToString(value Value) string {
	switch value.Kind {

	case lexer.T_VAL_NIL:
		return "nil"

	case lexer.T_VAL_BOOL:
		val := self.stockBytes[value.Pos]
		if val == 0 {
			return "false"
		}
		return "true"

	case lexer.T_VAL_STR:
		return self.stockStr[value.Pos]

	case lexer.T_VAL_INT:
		return strconv.FormatInt(self.stockInt[value.Pos], 10)

	case lexer.T_VAL_FLOAT:
		return strconv.FormatFloat(self.stockFloat[value.Pos], 'g', 10, 64)

	case lexer.T_VAL_LIST:
		return "[]"

	case lexer.T_VAL_LIST_BOOL:
		vals := []string{}
		for _, val := range self.stockListBytes[value.Pos] {
			if val == 0 {
				vals = append(vals, "false")
			} else {
				vals = append(vals, "true")
			}
		}
		return "[" + strings.Join(vals, ",") + "]"

	case lexer.T_VAL_LIST_STR:
		vals := []string{}
		for _, val := range self.stockListStr[value.Pos] {
			vals = append(vals, val)
		}
		return "[" + strings.Join(vals, ",") + "]"

	case lexer.T_VAL_LIST_INT:
		vals := []string{}
		for _, val := range self.stockListInt[value.Pos] {
			vals = append(vals, strconv.FormatInt(val, 10))
		}
		return "[" + strings.Join(vals, ",") + "]"

	case lexer.T_VAL_LIST_FLOAT:
		vals := []string{}
		for _, val := range self.stockListFloat[value.Pos] {
			vals = append(vals, strconv.FormatFloat(val, 'g', 10, 64))
		}
		return "[" + strings.Join(vals, ",") + "]"

	case lexer.T_VAL_MAP:
		vals := []string{"map{"}
		hasValue := false
		for nm, val := range self.stockMap[value.Pos] {
			if hasValue {
				vals = append(vals, ", ")
			}
			hasValue = true
			vals = append(vals, nm+":"+self.ToString(val))
		}
		vals = append(vals, "}")
		return strings.Join(vals, "")
	}

	return ""
}

func (self *Parser) getExprValue() Value {
	tk := self.getToken()
	switch tk.Kind {

	case lexer.T_VAL_BOOL:
		var val byte
		if tk.Val == "true" {
			val = 1
		}
		pos := uint32(len(self.stockBytes))
		self.stockBytes = append(self.stockBytes, val)
		return Value{
			Kind: tk.Kind,
			Pos:  pos,
		}

	case lexer.T_VAL_STR:
		pos := uint32(len(self.stockStr))
		self.stockStr = append(self.stockStr, tk.Val)
		return Value{
			Kind: tk.Kind,
			Pos:  pos,
		}

	case lexer.T_VAL_INT:
		val, _ := strconv.ParseInt(tk.Val, 10, 64)
		pos := uint32(len(self.stockInt))
		self.stockInt = append(self.stockInt, val)
		return Value{
			Kind: tk.Kind,
			Pos:  pos,
		}

	case lexer.T_VAL_FLOAT:
		val, _ := strconv.ParseFloat(tk.Val, 64)
		pos := uint32(len(self.stockFloat))
		self.stockFloat = append(self.stockFloat, val)
		return Value{
			Kind: tk.Kind,
			Pos:  pos,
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
			case lexer.T_EOL:
			case lexer.T_CLOSE_BRACKET:
				return value

			case lexer.T_VAL_BOOL:
				valueProvided = true
				if value.Kind == lexer.T_VAL_LIST {
					value.Kind = lexer.T_VAL_LIST_BOOL
					value.Pos = uint32(len(self.stockListBytes))
					self.stockListBytes = append(self.stockListBytes, []byte{})
				} else if value.Kind != lexer.T_VAL_LIST_BOOL {
					self.addGetValueListErr(tk)
					continue
				}
				var val byte
				if tk.Val == "true" {
					val = 1
				}
				self.stockListBytes[value.Pos] = append(self.stockListBytes[value.Pos], val)

			case lexer.T_VAL_STR:
				valueProvided = true
				if value.Kind == lexer.T_VAL_LIST {
					value.Kind = lexer.T_VAL_LIST_STR
					value.Pos = uint32(len(self.stockListStr))
					self.stockListStr = append(self.stockListStr, []string{})
				} else if value.Kind != lexer.T_VAL_LIST_STR {
					self.addGetValueListErr(tk)
					continue
				}
				self.stockListStr[value.Pos] = append(self.stockListStr[value.Pos], tk.Val)

			case lexer.T_VAL_INT:
				valueProvided = true
				if value.Kind == lexer.T_VAL_LIST {
					value.Kind = lexer.T_VAL_LIST_INT
					value.Pos = uint32(len(self.stockListInt))
					self.stockListInt = append(self.stockListInt, []int64{})
				} else if value.Kind != lexer.T_VAL_LIST_INT {
					self.addGetValueListErr(tk)
					continue
				}
				val, _ := strconv.ParseInt(tk.Val, 10, 64)
				self.stockListInt[value.Pos] = append(self.stockListInt[value.Pos], val)

			case lexer.T_VAL_FLOAT:
				valueProvided = true
				if value.Kind == lexer.T_VAL_LIST {
					value.Kind = lexer.T_VAL_LIST_FLOAT
					value.Pos = uint32(len(self.stockListFloat))
					self.stockListFloat = append(self.stockListFloat, []float64{})
				} else if value.Kind != lexer.T_VAL_LIST_FLOAT {
					self.addGetValueListErr(tk)
					continue
				}
				val, _ := strconv.ParseFloat(tk.Val, 64)
				self.stockListFloat[value.Pos] = append(self.stockListFloat[value.Pos], val)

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
	pos := uint32(len(self.stockMap))
	self.stockMap = append(self.stockMap, map[string]Value{})
	value := Value{
		Kind: lexer.T_VAL_MAP,
		Pos:  pos,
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

			case lexer.T_VAL_BOOL,
				lexer.T_VAL_STR,
				lexer.T_VAL_INT,
				lexer.T_VAL_FLOAT:

				val := self.getExprValue()
				self.stockMap[pos][propName] = val
				state = ValMapStateValued

			case lexer.T_OPEN_BRACKET:
				self.cursor++
				val := self.getListValue()
				self.stockMap[pos][propName] = val
				state = ValMapStateValued

			case lexer.T_OPEN_CURLY:
				self.cursor++
				val := self.getMapValue()
				self.stockMap[pos][propName] = val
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

func (self *Parser) addGetValueListErr(tk lexer.Token) {
	msg := "Type [%s] different of first item type [%s]."
	msg = fmt.Sprintf(msg, tk.Kind.Name(), self.sJfSetListInst.Kind.Name())
	self.addError(msg)
}
