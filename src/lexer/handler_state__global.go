package lexer

import "fmt"

type HandlerStateGlobal struct{}

func (state HandlerStateGlobal) init(*Scanner)          {}
func (state HandlerStateGlobal) captureErrors(*Scanner) {}

func (state HandlerStateGlobal) handle(scanner *Scanner) {
	char := scanner.filesSource[scanner.fileActive].data[scanner.cursor]

	switch char {

	case '\r', ' ':
		scanner.addToken()
		scanner.tick(1)

	case ',':
		if scanner.eol[0] != 0 {
			msg := "Separator unexpected. End of line found at [%d:%d]"
			scanner.errors = append(scanner.errors, TokenErr{
				Lin: scanner.lin,
				Col: scanner.col,
				Msg: fmt.Sprintf(msg, scanner.eol[0], scanner.eol[1]),
			})
			scanner.addToken()
			scanner.tick(1)
			return
		}

		if scanner.token.Kind != T_NONE {
			scanner.addToken()
		} else if scanner.sep[0] != 0 {
			msg := "One separator was already used at [%d:%d]"
			scanner.errors = append(scanner.errors, TokenErr{
				Lin: scanner.lin,
				Col: scanner.col,
				Msg: fmt.Sprintf(msg, scanner.sep[0], scanner.sep[1]),
			})
			scanner.addToken()
			scanner.tick(1)
			return
		}

		lin := scanner.lin
		col := scanner.col
		scanner.token = Token{
			Ini:  scanner.cursor,
			Lin:  scanner.lin,
			Col:  scanner.col,
			Kind: T_SEP,
		}
		scanner.tick(1)
		scanner.addToken()

		scanner.sep = [2]int{lin, col}
		return

	case '\n':
		scanner.addToken()

		if scanner.sep[0] != 0 {
			msg := "After separator was expected something at [%d:%d]"
			scanner.errors = append(scanner.errors, TokenErr{
				Lin: scanner.lin,
				Col: scanner.col,
				Msg: fmt.Sprintf(msg, scanner.sep[0], scanner.sep[1]),
			})
		}

		if scanner.eol[0] == 0 {
			scanner.token = Token{
				Ini:  scanner.cursor,
				Lin:  scanner.lin,
				Col:  scanner.col,
				Kind: T_EOL,
			}
			scanner.cursor++
			scanner.addToken()
			scanner.eol = [2]int{scanner.lin, scanner.col}
		} else {
			scanner.cursor++
		}

		scanner.lin++
		scanner.col = 1
		return

	default:
		if scanner.token.Kind == 0 {
			scanner.token = Token{
				Lin: scanner.lin,
				Col: scanner.col,
				Ini: scanner.cursor,
			}

			if scanner.GetKindFromFirstChar() {
				return
			}

			if scanner.CaptureSymbol() {
				return
			}

			scanner.token.Kind = T_INVALID
			scanner.token.Val += string(char)
			scanner.tick(1)
			return
		}

		if scanner.GetKindFromSequentialChar() {
			scanner.tick(1)
			return
		}

		if scanner.CaptureSymbol() {
			return
		}

		scanner.token.Kind = T_INVALID
		scanner.token.Val += string(scanner.filesSource[scanner.fileActive].data[scanner.cursor])
		scanner.tick(1)
	}
}
