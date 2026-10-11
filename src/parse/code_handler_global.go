package parse

type CodeHandlerGlobal struct {
	StateHandlerBasic
}

func (self *CodeHandlerGlobal) parse() {
}

/*
	    p.genData.GenExportIni()

		next_tk := p.consume(false)

		switch next_tk.Kind {

		case lexer.T_OPEN_BRACKET:
			handleListIni(p)

		case lexer.T_OPEN_CURLY:
			handleObjectIni(p)

		case lexer.T_VAL_BOOL,
			lexer.T_VAL_FLOAT,
			lexer.T_VAL_INT,
			lexer.T_VAL_NIL,
			lexer.T_VAL_STR:
			dataHandleAddScalarValue(p)
		}
*/
