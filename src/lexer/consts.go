package lexer

import (
	"strconv"
	"time"
)

func (self TokenHandler) GetConstVal(tk Token) string {
	switch tk.Val {

	case "FILE":
		return self.filename

	case "LINE":
		return strconv.Itoa(tk.Lin)

	case "DATE":
		return time.Now().Format("2006-01-02")

	case "TIME":
		now := time.Now()
		return strconv.Itoa(now.Hour()) + now.Format(":04:05")
	}

	return ""
}
