package lexer

import (
	"fmt"
	"os"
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

func (self *Scanner) DebugTokens() {
	for _, source := range self.filesSource {
		msg := CBlue + "\nLEXING %s - Tokens (%d):\n" + CNormal
		msg = fmt.Sprintf(msg, source.filename, len(source.tokens))
		fmt.Println(msg)

		headers := []string{
			"LANG",
			"  INI-FIM  ",
			"  LIN:COL  ",
			"SCOPE",
			"TOKEN               ",
			"LENGTH",
			"CONTENT",
		}
		seps := []string{
			"----",
			"-----------",
			"-----------",
			"-----",
			"--------------------",
			"------",
			"-------",
		}
		fmt.Println(strings.Join(headers, " "))
		fmt.Println(strings.Join(seps, " "))
		for _, i := range source.tokens {
			t := self._tokens[i]
			clr1 := ""
			clr2 := ""
			clr3 := CNormal

			if t.Ignore {
				clr1 = CGrey
				clr3 = CNormal
			} else {
				switch t.Kind {
				case T_EOL, T_SEP:
					clr1 = CBlue
				case T_VAL_STR, T_VAL_INT, T_VAL_FLOAT:
					clr2 = CPink
				case T_INVALID:
					clr1 = CRed
				default:
					clr3 = CNormal
				}
			}

			row := []string{}

			// LANGUAGE
			lang := t.Lang.Name()
			lang = (lang + "  ")[:4]
			row = append(row, lang)

			// INI-FIM
			ini := strconv.Itoa(t.Ini)
			ini = ("    " + ini)[len(ini)-1:]
			end := strconv.Itoa(t.End)
			end = (end + "    ")[:5]
			ini_fim := ini + "-" + end
			row = append(row, ini_fim)

			// LIN:COL
			lin := strconv.Itoa(t.Lin)
			lin = ("     " + lin)[len(lin):]
			col := strconv.Itoa(t.Col)
			col = (col + "     ")[:5]
			lin_col := lin + ":" + col
			row = append(row, lin_col)

			// SCOPE
			var scope string
			if val, ok := source.scopeIndexes[i]; !ok {
				scope = " "
			} else {
				scope = string(val)

				if val == '+' {
					clr1 = CGreen
				} else {
					clr1 = COrange
				}
				clr3 = CNormal
			}
			if t.ScopeLevel == 0 {
				scope += "    "
			} else {
				scope_level := strconv.Itoa(int(t.ScopeLevel))
				scope += (scope_level + "   ")[len(scope_level)-1:]
			}
			row = append(row, scope)

			// TOKEN
			tname := (t.Kind.Name() + "                    ")[:20]
			row = append(row, tname)

			// LENGTH
			length := strconv.Itoa(t.Len)
			length = (length + "     ")[len(length)-1:]
			row = append(row, length)

			// VAL
			val := strings.ReplaceAll(string(t.Val), "\r", "")
			if len(val) > 30 {
				val = val[:28] + "..."
			}
			val = clr2 + strings.ReplaceAll(val, "\n", "↵")
			row = append(row, val)

			// PRINT
			fmt.Print(clr1 + strings.Join(row, " ") + clr3 + "\n")
			if t.Kind == T_EOL {
				fmt.Println()
				continue
			}
		}

		fmt.Println()
	}

	msg := CBlue + "\nLEXING FINAL - Tokens (%d):\n" + CNormal
	msg = fmt.Sprintf(msg, len(self.tokens))
	fmt.Println(msg)

	if self.filename != "" {
		for i := range self.filesSource {
			fmt.Println("  ", i+1, "-", self.filesSource[i].filename)
		}
		fmt.Println()
	}

	headers := []string{
		"LANG",
		"FILE",
		"  INI-FIM  ",
		"  LIN:COL  ",
		"TOKEN               ",
		"LENGTH",
		"CONTENT",
	}
	seps := []string{
		"----",
		"----",
		"-----------",
		"-----------",
		"--------------------",
		"------",
		"-------",
	}
	fmt.Println(strings.Join(headers, " "))
	fmt.Println(strings.Join(seps, " "))
	for i := range self.tokens {
		t := self.tokens[i]
		clr1 := ""
		clr2 := ""
		clr3 := CNormal

		if t.Ignore {
			clr1 = CGrey
			clr3 = CNormal
		} else {
			switch t.Kind {
			case T_EOL, T_SEP:
				clr1 = CBlue
			case T_VAL_STR, T_VAL_INT, T_VAL_FLOAT:
				clr2 = CPink
			case T_INVALID:
				clr1 = CRed
			default:
				clr3 = CNormal
			}
		}

		row := []string{}

		// LANGUAGE
		lang := t.Lang.Name()
		lang = (lang + "  ")[:4]
		row = append(row, lang)

		// FILE
		file := strconv.Itoa(t.FileIdx + 1)
		file = (file + "   ")[:4]
		row = append(row, file)

		// INI-FIM
		ini := strconv.Itoa(t.Ini)
		ini = ("    " + ini)[len(ini)-1:]
		end := strconv.Itoa(t.End)
		end = (end + "    ")[:5]
		ini_fim := ini + "-" + end
		row = append(row, ini_fim)

		// LIN:COL
		lin := strconv.Itoa(t.Lin)
		lin = ("     " + lin)[len(lin):]
		col := strconv.Itoa(t.Col)
		col = (col + "     ")[:5]
		lin_col := lin + ":" + col
		row = append(row, lin_col)

		// TOKEN
		tname := (t.Kind.Name() + "                    ")[:20]
		row = append(row, tname)

		// LENGTH
		length := strconv.Itoa(t.Len)
		length = (length + "     ")[len(length)-1:]
		row = append(row, length)

		// VAL
		val := strings.ReplaceAll(string(t.Val), "\r", "")
		if len(val) > 30 {
			val = val[:28] + "..."
		}
		val = clr2 + strings.ReplaceAll(val, "\n", "↵")
		row = append(row, val)

		// PRINT
		fmt.Print(clr1 + strings.Join(row, " ") + clr3 + "\n")
		if t.Kind == T_EOL {
			fmt.Println()
			continue
		}
	}

	fmt.Println()
}

func (self *Scanner) DebugErrors(cli bool) {
	if !self.hasErrors {
		return
	}

	for _, source := range self.filesSource {
		if len(source.errors) == 0 {
			continue
		}

		msg := "\nLEXING %s - Errors (%d):\n"
		if cli {
			msg = CRed + msg + CNormal
		}
		msg = fmt.Sprintf(msg, source.filename, len(source.errors))
		fmt.Println(msg)

		for _, err := range source.errors {
			msg := "   %d:%d - %s"
			msg = fmt.Sprintf(msg, err.Lin, err.Col, err.Msg)
			fmt.Println(msg)
		}
		fmt.Println()
	}

	fmt.Println()
	os.Exit(1)
}
