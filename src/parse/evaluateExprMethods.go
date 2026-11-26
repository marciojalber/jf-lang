package parse

import (
	"encoding/binary"
	"fmt"

	"github.com/marciojalber/dml4/src/lexer"
)

func (self *Parser) evaluateExprMethodLen(value Value) Value {
	var val int64
	switch value.Kind {
	case lexer.T_VAL_STR:
		val = int64(len(value.ValStr))
	case lexer.T_VAL_LIST, lexer.T_VAL_MAP:
		val = int64(len(value.ValList))
	default:
		msg := "Trying to get .len of [%s]"
		msg = fmt.Sprintf(msg, value.Kind.Name())
		self.addError(msg)
	}

	var b [8]byte
	binary.LittleEndian.PutUint64(b[:], uint64(val))

	return Value{
		Kind:     lexer.T_VAL_INT,
		ValBytes: b,
	}
}

func evaluateExprMethodKind(value Value) Value {
	val := value.Kind.GetValName()
	if value.Kind == lexer.T_VAL_LIST {
		val += "[" + value.ListKind.GetValName() + "]"
	}

	return Value{
		Kind:   lexer.T_VAL_STR,
		ValStr: val,
	}
}
