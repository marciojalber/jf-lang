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

		switch tk.Kind {
		case lexer.T_VAL_BOOL:
			var val byte
			if tk.Val == "true" {
				val = 1
			}
			self.values[self.sJfSetName] = Value{
				Kind:     tk.Kind,
				ValBytes: []byte{val},
			}
			self.jfSetShiftState()

		case lexer.T_VAL_STR:
			val := []byte(tk.Val)
			self.values[self.sJfSetName] = Value{
				Kind:     tk.Kind,
				Extra:    uint32(len(val)),
				ValBytes: val,
			}
			self.jfSetShiftState()

		case lexer.T_VAL_INT:
			val, err := strconv.ParseInt(tk.Val, 10, 64)
			if err != nil {
				self.addError("Non int value given as int")
			}
			var b [8]byte
			binary.LittleEndian.PutUint64(b[:], uint64(val))
			self.values[self.sJfSetName] = Value{
				Kind:     tk.Kind,
				ValBytes: b[:],
			}
			self.jfSetShiftState()

		case lexer.T_VAL_FLOAT:
			val, err := strconv.ParseFloat(tk.Val, 64)
			if err != nil {
				self.addError("Non float value given as float")
			}
			var b [8]byte
			binary.LittleEndian.PutUint64(b[:], uint64(val))
			self.values[self.sJfSetName] = Value{
				Kind:     tk.Kind,
				ValBytes: b[:],
			}
			self.jfSetShiftState()

		case lexer.T_OPEN_BRACKET:
			self.sJfSetState = sJfSetList
			self.sJfSetListInst = Value{
				Kind: lexer.T_VAL_LIST,
			}
		}

	// LIST waiting value
	case sJfSetList:
		switch tk.Kind {
		case lexer.T_VAL_BOOL,
			lexer.T_VAL_STR,
			lexer.T_VAL_INT,
			lexer.T_VAL_FLOAT:

			if self.sJfSetListInst.ListKind == 0 {
				self.sJfSetListInst.ListKind = tk.Kind
			} else if self.sJfSetListInst.ListKind != tk.Kind {
				msg := "Type [%s] different of first item type [%s]."
				msg = fmt.Sprintf(msg, tk.Kind.Name(), self.sJfSetListInst.ListKind.Name())
				self.addError(msg)
			}
		}

		switch tk.Kind {
		case lexer.T_CLOSE_BRACKET:
			self.values[self.sJfSetName] = self.sJfSetListInst
			self.jfSetShiftState()

		case lexer.T_VAL_BOOL:
			var val byte = 0
			if tk.Val == "true" {
				val = 1
			}
			value := Value{
				Kind:     lexer.T_VAL_BOOL,
				ValBytes: []byte{val},
			}
			self.sJfSetListInst.ValList = append(self.sJfSetListInst.ValList, value)
			self.sJfSetState = sJfSetListValued

		case lexer.T_VAL_STR:
			val := []byte(tk.Val)
			value := Value{
				Kind:     tk.Kind,
				Extra:    uint32(len(val)),
				ValBytes: val,
			}
			self.sJfSetListInst.ValList = append(self.sJfSetListInst.ValList, value)
			self.sJfSetState = sJfSetListValued

		case lexer.T_VAL_INT:
			val, err := strconv.ParseInt(tk.Val, 10, 64)
			if err != nil {
				self.addError("Non int value given as int")
			}
			var b [8]byte
			binary.LittleEndian.PutUint64(b[:], uint64(val))
			value := Value{
				Kind:     tk.Kind,
				ValBytes: b[:],
			}
			self.sJfSetListInst.ValList = append(self.sJfSetListInst.ValList, value)
			self.sJfSetState = sJfSetListValued

		case lexer.T_VAL_FLOAT:
			val, err := strconv.ParseFloat(tk.Val, 64)
			if err != nil {
				self.addError("Non float value given as float")
			}
			var b [8]byte
			binary.LittleEndian.PutUint64(b[:], uint64(val))
			value := Value{
				Kind:     tk.Kind,
				ValBytes: b[:],
			}
			self.sJfSetListInst.ValList = append(self.sJfSetListInst.ValList, value)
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
			self.values[self.sJfSetName] = self.sJfSetListInst
			self.jfSetShiftState()
		}
	}
}

func (self *Parser) jfSetShiftState() {
	self.sJfSetState = sJfSetNone
	self.shiftState()
}
