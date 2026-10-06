package lexer

import (
	"fmt"
	"strconv"
	"strings"
)

const (
	CPink   = "\033[38;5;218m"
	CRed    = "\033[38;2;255;50;0m"
	COrange = "\033[38;2;255;200;0m"
	CBlue   = "\033[94m"
	CGreen  = "\033[92m"
	CGrey   = "\033[38;2;75;75;75m"
	CNormal = "\033[0m"

	SBold  = "\033[1m"
	SUnder = "\033[4m"
)

func (self *TokenHandler) DebugTokens() {
	fmt.Println("  LIN:COL   IGN TOKEN           SCOPE LENGTH CONTENT")
	fmt.Println("----------- --- --------------- ----- ------ ------------------------------")
	for i, t := range self.tokens {
		clr1 := ""
		clr2 := ""
		clr3 := ""
		lin := strconv.Itoa(t.Lin)
		lin = ("     " + lin)[len(lin):]
		col := strconv.Itoa(t.Col)
		col = (col + "     ")[:5]
		ign := "   "

		if t.Ignore {
			ign = "Yes"
			clr1 = CGrey
			clr3 = CNormal
		}

		switch t.Kind {
		case T_EOL:
			clr1 = CBlue
			clr3 = CNormal
		case T_INVALID:
			clr1 = CRed
			clr3 = CNormal
		}

		tname := (t.Kind.Name() + "               ")[:15]
		scope := "     "
		if val, ok := self.scopeIndexes[i]; ok {
			scope = "  " + string(val) + "  "

			if val == '+' {
				clr1 = CGreen
			} else {
				clr1 = COrange
			}
			clr3 = CNormal
		}
		val := strings.ReplaceAll(string(t.Val), "\r", "")
		if len(val) > 30 {
			val = val[:28] + "..."
		}
		val = strings.ReplaceAll(val, "\n", "↵")
		msg := clr1 + "%s:%s %s %s %s %s %s%s\n" + clr3
		length := (strconv.Itoa(t.Len) + "     ")[:6]
		fmt.Printf(msg, lin, col, ign, tname, scope, length, clr2, val)
		if t.Kind == T_EOL {
			fmt.Println()
			continue
		}
	}
}

func (self *TokenHandler) DebugErrors() {
	if len(self.errors) == 0 {
		return
	}

	msg := CRed + "\nErrors (%d):\n" + CNormal
	msg = fmt.Sprintf(msg, len(self.errors))
	fmt.Println(msg)

	for _, err := range self.errors {
		msg := "   %d:%d - %s"
		msg = fmt.Sprintf(msg, err.Lin, err.Col, err.Msg)
		fmt.Println(msg)
	}
}
