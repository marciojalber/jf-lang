package parse

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/marciojalber/dml4/src/lexer"
)

type sJfSetState uint8

const (
	sJfSetNone sJfSetState = iota
	sJfSetNamed
)

type handlerStateJfSet struct {
	values map[string]Value
	vBytes []byte
	vInt   []int64
	vFloat []float64
	vArr   []uint32
	// @todo
	// vObj   []map[string]Value

	sJfSetState sJfSetState
	sJfSetName  string
}

type Value struct {
	Kind    lexer.TokenKind
	ArrKind lexer.TokenKind
	Pos     uint32
	Len     uint32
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

func (self *Parser) Value(name string) (lexer.TokenKind, string, error) {
	val, ok := self.values[name]
	if !ok {
		msg := "Value [%s] was not set"
		msg = fmt.Sprintf(msg, name)
		return 0, "", errors.New(msg)
	}

	switch val.Kind {

	case lexer.T_VAL_NIL:
		return val.Kind, "nil", nil

	case lexer.T_VAL_BOOL:
		value := self.vBytes[val.Pos]
		if value == 1 {
			return val.Kind, "true", nil
		}
		return val.Kind, "false", nil

	case lexer.T_VAL_STR:
		return val.Kind, string(self.vBytes[val.Pos : val.Pos+val.Len]), nil

	case lexer.T_VAL_INT:
		return val.Kind, strconv.FormatInt(self.vInt[val.Pos], 10), nil

	case lexer.T_VAL_FLOAT:
		return val.Kind, strconv.FormatFloat(self.vFloat[val.Pos], 'g', 10, 64), nil

	default:
		msg := "No string return defined to value of type [%s]"
		msg = fmt.Sprintf(msg, val.Kind.Name())
		return val.Kind, "", errors.New(msg)
	}
}

func (self *Parser) handleStateJfSet(tk lexer.Token) {
	switch self.sJfSetState {
	case sJfSetNone:
		if tk.Kind == lexer.T_IDENT {
			self.sJfSetName = tk.Val
			self.sJfSetState = sJfSetNamed
			fmt.Println(self.sJfSetName)
		} else {
			self.expected("value identifier")
		}

	case sJfSetNamed:
		switch tk.Kind {
		case lexer.T_VAL_NIL:
			self.values[self.sJfSetName] = Value{
				Kind: tk.Kind,
			}
			self.jfSetShiftState()

		case lexer.T_VAL_BOOL:
			start := uint32(len(self.vBytes))
			self.values[self.sJfSetName] = Value{
				Kind: tk.Kind,
				Pos:  start,
			}
			var val byte = 0
			if tk.Val == "true" {
				val = 1
			}
			self.vBytes[start] = val // or append
			self.jfSetShiftState()

		case lexer.T_VAL_STR:
			length := uint32(len(self.vBytes))
			val := []byte(tk.Val)
			self.values[self.sJfSetName] = Value{
				Kind: tk.Kind,
				Pos:  length,
				Len:  uint32(len(val)),
			}
			self.vBytes = append(self.vBytes, val...)
			self.jfSetShiftState()

		case lexer.T_VAL_INT:
			length := uint32(len(self.vInt))
			val, err := strconv.ParseInt(tk.Val, 10, 64)
			if err != nil {
				self.addError("Non int value given as int")
			}
			self.values[self.sJfSetName] = Value{
				Kind: tk.Kind,
				Pos:  length,
			}
			self.vInt = append(self.vInt, val)
			self.jfSetShiftState()

		case lexer.T_VAL_FLOAT:
			length := uint32(len(self.vFloat))
			val, err := strconv.ParseFloat(tk.Val, 64)
			if err != nil {
				self.addError("Non float value given as float")
			}
			self.values[self.sJfSetName] = Value{
				Kind: tk.Kind,
				Pos:  length,
			}
			self.vFloat = append(self.vFloat, val)
			self.jfSetShiftState()

		default:
			msg := fmt.Sprintf("Type '%s' don't supported for value set.", tk.Kind.GetValName())
			self.addError(msg)
		}
	}
}

func (self *Parser) jfSetShiftState() {
	self.sJfSetState = sJfSetNamed
	self.shiftState()
}
