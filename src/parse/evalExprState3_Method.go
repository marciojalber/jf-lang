package parse

import (
	"fmt"
	"strconv"

	"github.com/marciojalber/dml4/src/lexer"
)

func (self *Parser) evalExprStateMethod(tk lexer.Token) bool {
	lastValue := len(self.evalValues) - 1

	switch tk.Kind {
	case lexer.T_IDENT:
		switch tk.Val {

		// Vals
		case "neg":
			self.evalExprMethodNeg(lastValue)

		case "bool":
			self.evalExprMethodBool(lastValue)

		case "str":
			self.evalExprMethodStr(lastValue)

		case "int":
			self.evalExprMethodInt(lastValue)

		case "float":
			self.evalExprMethodFloat(lastValue)

		// Others
		case "keys":
			self.evalExprMethodKeys(lastValue)

		case "kind":
			self.evalExprMethodKind(lastValue)

		case "len":
			self.evalExprMethodLen(lastValue)

		default:
			msg := "There is no method called [" + tk.Val + "]"
			self.addError(msg)
		}

	case lexer.T_CLOSE_PAREN:
		self.expected("some prop or method")
		if self.evalPreced != 0 {
			self.evalPreced -= evalPrecedAdd
		} else {
			return true
		}

	default:
		self.expected("some method")
	}

	self.evalState = EvalStateValue
	return false
}

func (self *Parser) evalExprMethodNeg(lastValue int) {
	idx := uint32(len(self.storeBytes))
	value := self.evalValues[lastValue]
	switch self.evalValues[lastValue].Kind {

	case lexer.T_VAL_BOOL:
		var val = self.storeBytes[value.Pos]
		if val == 0 {
			val = 1
		} else {
			val = 0
		}
		self.storeBytes = append(self.storeBytes, val)
		self.evalValues[lastValue] = Value{Kind: lexer.T_VAL_BOOL, Pos: idx}

	case lexer.T_VAL_STR:
		var val byte
		if len(self.storeStr[value.Pos]) == 0 {
			val = 1
		}
		self.storeBytes = append(self.storeBytes, val)
		self.evalValues[lastValue] = Value{Kind: lexer.T_VAL_BOOL, Pos: idx}

	case lexer.T_VAL_INT:
		var val byte
		if self.storeInt[value.Pos] == 0 {
			val = 1
		}
		self.storeBytes = append(self.storeBytes, val)
		self.evalValues[lastValue] = Value{Kind: lexer.T_VAL_BOOL, Pos: idx}

	case lexer.T_VAL_FLOAT:
		var val byte
		if self.storeFloat[value.Pos] == 0.0 {
			val = 1
		}
		self.storeBytes = append(self.storeBytes, val)
		self.evalValues[lastValue] = Value{Kind: lexer.T_VAL_BOOL, Pos: idx}

	case lexer.T_VAL_LIST:
		self.storeBytes = append(self.storeBytes, 1)
		self.evalValues[lastValue] = Value{Kind: lexer.T_VAL_BOOL, Pos: idx}

	case lexer.T_VAL_LIST_BOOL:
		self.storeBytes = append(self.storeBytes, 0)
		self.evalValues[lastValue] = Value{Kind: lexer.T_VAL_BOOL, Pos: idx}

	case lexer.T_VAL_LIST_STR:
		self.storeBytes = append(self.storeBytes, 0)
		self.evalValues[lastValue] = Value{Kind: lexer.T_VAL_BOOL, Pos: idx}

	case lexer.T_VAL_LIST_INT:
		self.storeBytes = append(self.storeBytes, 0)
		self.evalValues[lastValue] = Value{Kind: lexer.T_VAL_BOOL, Pos: idx}

	case lexer.T_VAL_LIST_FLOAT:
		self.storeBytes = append(self.storeBytes, 0)
		self.evalValues[lastValue] = Value{Kind: lexer.T_VAL_BOOL, Pos: idx}

	case lexer.T_VAL_MAP:
		self.storeBytes = append(self.storeBytes, 0)
		self.evalValues[lastValue] = Value{Kind: lexer.T_VAL_BOOL, Pos: idx}
	}
}

func (self *Parser) evalExprMethodLen(lastValue int) {
	idx := uint32(len(self.storeInt))
	value := self.evalValues[lastValue]
	switch self.evalValues[lastValue].Kind {

	case lexer.T_VAL_NIL:
		self.storeInt = append(self.storeInt, 0)
		self.evalValues[lastValue] = Value{Kind: lexer.T_VAL_INT, Pos: idx}
		self.addError("Can't get length from nil value")

	case lexer.T_VAL_BOOL:
		self.storeInt = append(self.storeInt, 0)
		self.evalValues[lastValue] = Value{Kind: lexer.T_VAL_INT, Pos: idx}
		self.addError("Can't get length from bool value")

	case lexer.T_VAL_STR:
		self.storeInt = append(self.storeInt, int64(len(self.storeStr[value.Pos])))
		self.evalValues[lastValue] = Value{Kind: lexer.T_VAL_INT, Pos: idx}

	case lexer.T_VAL_LIST:
		self.storeInt = append(self.storeInt, 0)
		self.evalValues[lastValue] = Value{Kind: lexer.T_VAL_INT, Pos: idx}

	case lexer.T_VAL_LIST_BOOL:
		self.storeInt = append(self.storeInt, int64(len(self.storeListBytes[value.Pos])))
		self.evalValues[lastValue] = Value{Kind: lexer.T_VAL_INT, Pos: idx}

	case lexer.T_VAL_LIST_STR:
		self.storeInt = append(self.storeInt, int64(len(self.storeListStr[value.Pos])))
		self.evalValues[lastValue] = Value{Kind: lexer.T_VAL_INT, Pos: idx}

	case lexer.T_VAL_LIST_INT:
		self.storeInt = append(self.storeInt, int64(len(self.storeListInt[value.Pos])))
		self.evalValues[lastValue] = Value{Kind: lexer.T_VAL_INT, Pos: idx}

	case lexer.T_VAL_LIST_FLOAT:
		self.storeInt = append(self.storeInt, int64(len(self.storeListFloat[value.Pos])))
		self.evalValues[lastValue] = Value{Kind: lexer.T_VAL_INT, Pos: idx}

	case lexer.T_VAL_MAP:
		self.storeInt = append(self.storeInt, int64(len(self.storeMap[value.Pos])))
		self.evalValues[lastValue] = Value{Kind: lexer.T_VAL_INT, Pos: idx}
	}
}

func (self *Parser) evalExprMethodKeys(lastValue int) {
	value := self.evalValues[lastValue]

	if value.Kind == lexer.T_VAL_MAP {
		valMap := self.storeMap[self.evalValues[lastValue].Pos]
		values := make([]string, 0, len(valMap))
		for key := range valMap {
			values = append(values, key)
		}
		return
	}

	idx := uint32(len(self.storeListInt))
	values := []int64{}
	var length int

	switch value.Kind {
	case lexer.T_VAL_LIST:
	case lexer.T_VAL_LIST_BOOL:
		length = len(self.storeListBytes[value.Pos])

	case lexer.T_VAL_LIST_STR:
		length = len(self.storeListStr[value.Pos])

	case lexer.T_VAL_LIST_INT:
		length = len(self.storeListInt[value.Pos])

	case lexer.T_VAL_LIST_FLOAT:
		length = len(self.storeListFloat[value.Pos])

	default:
		self.addError("Method ::keys is allowed only for map values")
		self.evalValues[lastValue] = Value{
			Kind: lexer.T_VAL_NIL,
			Pos:  idx,
		}
		return
	}

	values = make([]int64, length)
	for val := range length {
		values[val] = int64(val)
	}

	self.storeListInt = append(self.storeListInt, values)
	self.evalValues[lastValue] = Value{
		Kind: lexer.T_VAL_LIST_INT,
		Pos:  idx,
	}
}

func (self *Parser) evalExprMethodKind(lastValue int) {
	value := self.evalValues[lastValue]
	val := value.Kind.GetValName()
	idx := uint32(len(self.storeStr))
	self.storeStr = append(self.storeStr, val)
	self.evalValues[lastValue] = Value{
		Kind: lexer.T_VAL_STR,
		Pos:  idx,
	}
}

func (self *Parser) evalExprMethodBool(lastValue int) {
	var val byte
	switch self.evalValues[lastValue].Kind {
	case lexer.T_VAL_NIL,
		lexer.T_VAL_LIST:
	case lexer.T_VAL_BOOL:
		if self.storeBytes[self.evalValues[lastValue].Pos] == 1 {
			val = 1
		}
	case lexer.T_VAL_STR:
		switch self.storeStr[self.evalValues[lastValue].Pos] {
		case "", "0", "false":
		default:
			val = 1
		}
	case lexer.T_VAL_INT:
		if self.storeInt[self.evalValues[lastValue].Pos] != 0 {
			val = 1
		}
	case lexer.T_VAL_FLOAT:
		if self.storeInt[self.evalValues[lastValue].Pos] != 0 {
			val = 1
		}
	case lexer.T_VAL_LIST_BOOL:
		val = 1
	case lexer.T_VAL_LIST_STR:
		val = 1
	case lexer.T_VAL_LIST_INT:
		val = 1
	case lexer.T_VAL_LIST_FLOAT:
		val = 1
	case lexer.T_VAL_MAP:
		if len(self.storeMap[self.evalValues[lastValue].Pos]) != 0 {
			val = 1
		}
	}

	idx := uint32(len(self.storeBytes))
	self.storeBytes = append(self.storeBytes, val)
	self.evalValues[lastValue] = Value{
		Kind: lexer.T_VAL_BOOL,
		Pos:  idx,
	}
}

func (self *Parser) evalExprMethodStr(lastValue int) {
	val := self.ToString(self.evalValues[lastValue])
	idx := uint32(len(self.storeStr))
	self.storeStr = append(self.storeStr, val)

	self.evalValues[lastValue] = Value{
		Kind: lexer.T_VAL_STR,
		Pos:  idx,
	}
}

func (self *Parser) evalExprMethodInt(lastValue int) {
	var val int64
	switch kind := self.evalValues[lastValue].Kind; kind {
	case lexer.T_VAL_NIL:
	case lexer.T_VAL_BOOL:
		if self.storeBytes[self.evalValues[lastValue].Pos] == 1 {
			val = 1
		}
	case lexer.T_VAL_STR:
		val, _ = strconv.ParseInt(self.storeStr[self.evalValues[lastValue].Pos], 10, 64)
	case lexer.T_VAL_INT:
		val = self.storeInt[self.evalValues[lastValue].Pos]
	case lexer.T_VAL_FLOAT:
		val = int64(self.storeFloat[self.evalValues[lastValue].Pos])
	case lexer.T_VAL_LIST,
		lexer.T_VAL_LIST_BOOL,
		lexer.T_VAL_LIST_STR,
		lexer.T_VAL_LIST_INT,
		lexer.T_VAL_LIST_FLOAT,
		lexer.T_VAL_MAP:

		msg := "Value of type [%s] can't be cast to int"
		msg = fmt.Sprintf(msg, kind.GetValName())
		self.addError(msg)
	}

	idx := uint32(len(self.storeInt))
	self.storeInt = append(self.storeInt, val)
	self.evalValues[lastValue] = Value{
		Kind: lexer.T_VAL_INT,
		Pos:  idx,
	}
}

func (self *Parser) evalExprMethodFloat(lastValue int) {
	var val float64
	switch kind := self.evalValues[lastValue].Kind; kind {
	case lexer.T_VAL_NIL:
	case lexer.T_VAL_BOOL:
		if self.storeBytes[self.evalValues[lastValue].Pos] == 1 {
			val = 1.0
		}
	case lexer.T_VAL_STR:
		val, _ = strconv.ParseFloat(self.storeStr[self.evalValues[lastValue].Pos], 10)
	case lexer.T_VAL_INT:
		val = float64(self.storeInt[self.evalValues[lastValue].Pos])
	case lexer.T_VAL_FLOAT:
		val = self.storeFloat[self.evalValues[lastValue].Pos]
	case lexer.T_VAL_LIST,
		lexer.T_VAL_LIST_BOOL,
		lexer.T_VAL_LIST_STR,
		lexer.T_VAL_LIST_INT,
		lexer.T_VAL_LIST_FLOAT,
		lexer.T_VAL_MAP:

		msg := "Value of type [%s] can't be cast to int"
		msg = fmt.Sprintf(msg, kind.GetValName())
		self.addError(msg)
	}

	idx := uint32(len(self.storeFloat))
	self.storeFloat = append(self.storeFloat, val)
	self.evalValues[lastValue] = Value{
		Kind: lexer.T_VAL_FLOAT,
		Pos:  idx,
	}
}
