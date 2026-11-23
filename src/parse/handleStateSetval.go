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
	sJfSetList
	sJfSetListValued
)

type handlerStateJfSet struct {
	values map[string]Value
	vBytes []byte // Bool / string [ / bytes]
	vInt   []int64
	vFloat []float64
	vArr   [][]Value
	// @todo
	// vObj   []map[string]Value

	sJfSetState    sJfSetState
	sJfSetName     string
	sJfSetListIdx  int
	sJfSetListKind lexer.TokenKind
}

type Value struct {
	Kind    lexer.TokenKind
	ArrKind lexer.TokenKind
	Idx     uint32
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
		value := self.vBytes[val.Idx]
		if value == 1 {
			return val.Kind, "true", nil
		}
		return val.Kind, "false", nil

	case lexer.T_VAL_STR:
		return val.Kind, string(self.vBytes[val.Idx : val.Idx+val.Len]), nil

	case lexer.T_VAL_INT:
		return val.Kind, strconv.FormatInt(self.vInt[val.Idx], 10), nil

	case lexer.T_VAL_FLOAT:
		return val.Kind, strconv.FormatFloat(self.vFloat[val.Idx], 'g', 10, 64), nil

	default:
		msg := "No string return defined to value of type [%s]"
		msg = fmt.Sprintf(msg, val.Kind.Name())
		return val.Kind, "", errors.New(msg)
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
		case lexer.T_VAL_NIL:
			self.values[self.sJfSetName] = Value{
				Kind: tk.Kind,
			}
			self.jfSetShiftState()

		case lexer.T_VAL_BOOL:
			length := uint32(len(self.vBytes))
			self.values[self.sJfSetName] = Value{
				Kind: tk.Kind,
				Idx:  length,
			}
			var val byte = 0
			if tk.Val == "true" {
				val = 1
			}
			self.vBytes[length] = val // or append
			self.jfSetShiftState()

		case lexer.T_VAL_STR:
			length := uint32(len(self.vBytes))
			val := []byte(tk.Val)
			self.values[self.sJfSetName] = Value{
				Kind: tk.Kind,
				Idx:  length,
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
				Idx:  length,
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
				Idx:  length,
			}
			self.vFloat = append(self.vFloat, val)
			self.jfSetShiftState()

		case lexer.T_OPEN_BRACKET:
			self.sJfSetState = sJfSetList
			self.sJfSetListIdx = len(self.vArr)
			self.values[self.sJfSetName] = Value{
				Kind: lexer.T_VAL_ARR,
				Idx:  uint32(self.sJfSetListIdx),
			}
			self.vArr = append(self.vArr, []Value{})

		default:
			msg := fmt.Sprintf("Type '%s' don't supported for value set.", tk.Kind.GetValName())
			self.addError(msg)
		}

	// LIST waiting value
	case sJfSetList:
		switch tk.Kind {
		case lexer.T_VAL_BOOL,
			lexer.T_VAL_STR,
			lexer.T_VAL_INT,
			lexer.T_VAL_FLOAT:
			if self.sJfSetListKind == 0 {
				self.sJfSetListKind = tk.Kind
			} else if self.sJfSetListKind != tk.Kind {
				msg := "Value [%s] setted as array of [%s] receiving [%s]"
				msg = fmt.Sprintf(msg, self.sJfSetName, self.sJfSetListKind.Name(), tk.Kind.Name())
				self.addError(msg)
				return
			}
		}

		switch tk.Kind {

		case lexer.T_CLOSE_BRACKET:
			self.jfSetShiftState()

		case lexer.T_VAL_BOOL:
			length := uint32(len(self.vBytes))
			self.vArr[self.sJfSetListIdx] = append(self.vArr[self.sJfSetListIdx], Value{
				Kind: lexer.T_VAL_BOOL,
				Idx:  length,
			})
			var val byte = 0
			if tk.Val == "true" {
				val = 1
			}
			self.vBytes[length] = val // or append
			self.sJfSetState = sJfSetListValued

		case lexer.T_VAL_STR:
			length := uint32(len(self.vBytes))
			val := []byte(tk.Val)
			self.vArr[self.sJfSetListIdx] = append(self.vArr[self.sJfSetListIdx], Value{
				Kind: tk.Kind,
				Idx:  length,
				Len:  uint32(len(val)),
			})
			self.vBytes = append(self.vBytes, val...)
			self.sJfSetState = sJfSetListValued

		case lexer.T_VAL_INT:
			length := uint32(len(self.vInt))
			val, err := strconv.ParseInt(tk.Val, 10, 64)
			if err != nil {
				self.addError("Non int value given as int")
			}
			self.vArr[self.sJfSetListIdx] = append(self.vArr[self.sJfSetListIdx], Value{
				Kind: tk.Kind,
				Idx:  length,
			})
			self.vInt = append(self.vInt, val)
			self.sJfSetState = sJfSetListValued

		case lexer.T_VAL_FLOAT:
			length := uint32(len(self.vFloat))
			val, err := strconv.ParseFloat(tk.Val, 64)
			if err != nil {
				self.addError("Non float value given as float")
			}
			self.vArr[self.sJfSetListIdx] = append(self.vArr[self.sJfSetListIdx], Value{
				Kind: tk.Kind,
				Idx:  length,
			})
			self.vFloat = append(self.vFloat, val)
			self.sJfSetState = sJfSetListValued

		default:
			msg := fmt.Sprintf("Type '%s' don't supported for item of array in value set.", tk.Kind.GetValName())
			self.addError(msg)
		}

	// LIST waiting value
	case sJfSetListValued:
		switch tk.Kind {

		case lexer.T_SEP:
			self.sJfSetState = sJfSetList

		case lexer.T_CLOSE_BRACKET:
			self.jfSetShiftState()
		}
	}
}

func (self *Parser) jfSetShiftState() {
	self.sJfSetState = sJfSetNone
	self.shiftState()

	fmt.Println(self.values)
}
