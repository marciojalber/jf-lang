package parse

import (
	"strconv"

	"github.com/marciojalber/dml4/src/lexer"
)

type sJfRenderState uint8

const (
	sJfRenderStateNone sJfRenderState = iota
	sJfRenderStateBegan
	sJfRenderStateElNone
	sJfRenderStateElBegan
	sJfRenderStateProp
	sJfRenderStateContentNone
	sJfRenderStateContentBegan
)

func (self sJfRenderState) Name() string {
	switch self {
	case sJfRenderStateNone:
		return "sJfRenderStateNone"
	case sJfRenderStateBegan:
		return "sJfRenderStateBegan"
	case sJfRenderStateElNone:
		return "sJfRenderStateElNone"
	case sJfRenderStateElBegan:
		return "sJfRenderStateElBegan"
	case sJfRenderStateProp:
		return "sJfRenderStateProp"
	case sJfRenderStateContentNone:
		return "sJfRenderStateContentNone"
	case sJfRenderStateContentBegan:
		return "sJfRenderStateContentBegan"
	default:
		return ""
	}
}

type sJfRenderEl struct {
	id       int
	idParent int
	kind     string
	props    []sJfRenderElProp
	els      []int
}

type sJfRenderElProp struct {
	name string
	kind lexer.TokenKind
	val  string
}

type handlerStateJfRender struct {
	sJfRenderState     sJfRenderState
	sJfRenderLastID    int
	sJfRenderProcessed int
	sJfRenderEls       []sJfRenderEl
	sJfRenderPropNm    string
	sJfRenderElsParent []int
	sJfRenderHasValue  bool
}

func (self *Parser) handleStateJfRender(tk lexer.Token) {
	if tk.Kind == lexer.T_EOL {
		return
	}

	switch self.sJfRenderState {

	// Inside RENDER
	case sJfRenderStateNone:
		if tk.Kind == lexer.T_OPEN_CURLY {
			self.sJfRenderState = sJfRenderStateBegan
			return
		}

		self.expected(lexer.T_OPEN_CURLY.Pattern())
		return

	case sJfRenderStateBegan:
		switch tk.Kind {

		case lexer.T_IDENT:
			self.sJfRenderLastID++
			self.sJfRenderEls = append(self.sJfRenderEls, sJfRenderEl{
				id:   self.sJfRenderLastID,
				kind: tk.Val,
			})
			self.sJfRenderState = sJfRenderStateElNone
			return

		case lexer.T_CLOSE_CURLY:
			self.shiftState()
			self.addIR("list-end")
			return
		}

		self.expected(lexer.T_CLOSE_CURLY.Pattern() + " or some element 1")
		return

	// Inside ELEMENT
	case sJfRenderStateElNone:
		if tk.Kind == lexer.T_OPEN_CURLY {
			self.sJfRenderState = sJfRenderStateElBegan
			return
		}

		self.expected(lexer.T_OPEN_CURLY.Pattern())
		return

	case sJfRenderStateElBegan:
		switch tk.Kind {

		case lexer.T_IDENT:
			if tk.Val == "content" {
				self.sJfRenderState = sJfRenderStateContentNone
				self.sJfRenderElsParent = append(self.sJfRenderElsParent, self.sJfRenderLastID)
			} else {
				self.sJfRenderPropNm = tk.Val
				self.sJfRenderState = sJfRenderStateProp
			}
			return

		case lexer.T_CLOSE_CURLY:
			if len(self.sJfRenderElsParent) == 0 {
				self.sJfRenderState = sJfRenderStateBegan
				self.addJfRenderEls()
			} else {
				self.sJfRenderState = sJfRenderStateContentBegan
			}
			return
		}

		self.expected(lexer.T_CLOSE_CURLY.Pattern() + " or some element 2")
		return

	case sJfRenderStateProp:
		prop := sJfRenderElProp{
			name: self.sJfRenderPropNm,
			kind: tk.Kind,
		}

		switch tk.Kind {
		case lexer.T_VAL_NIL:
		case lexer.T_VAL_BOOL,
			lexer.T_VAL_STR,
			lexer.T_VAL_INT,
			lexer.T_VAL_FLOAT:
			prop.val = tk.Val

		case lexer.T_OPEN_PAREN:
			kind, val := self.evaluateExpr()
			prop.kind = kind
			prop.val = val

			/*
				kind, val, err := self.Value(tk.Val)
				if err != nil {
					self.addError(err.Error())
				} else if !self.values[tk.Val].IsScalar() {
					msg := "Variable [%s] is not scalar (%s)"
					msg = fmt.Sprintf(msg, tk.Val, tk.Kind.Name())
					self.addError(msg)
				} else {
					prop.kind = kind
					prop.val = val
				}
			*/

		default:
			self.expected("some value")
		}

		idx := self.sJfRenderLastID - 1 - self.sJfRenderProcessed
		self.sJfRenderEls[idx].props = append(self.sJfRenderEls[idx].props, prop)
		self.sJfRenderState = sJfRenderStateElBegan

	// Inside CONTENT
	case sJfRenderStateContentNone:
		if tk.Kind == lexer.T_OPEN_CURLY {
			self.sJfRenderState = sJfRenderStateContentBegan
			return
		}

		self.expected(lexer.T_OPEN_CURLY.Pattern())
		return

	case sJfRenderStateContentBegan:
		switch tk.Kind {

		case lexer.T_IDENT:
			self.sJfRenderLastID++
			idxParent := len(self.sJfRenderElsParent) - 1
			self.sJfRenderEls[idxParent].els = append(self.sJfRenderEls[idxParent].els, self.sJfRenderLastID)
			self.sJfRenderEls = append(self.sJfRenderEls, sJfRenderEl{
				id:       self.sJfRenderLastID,
				idParent: self.sJfRenderEls[idxParent].id,
				kind:     tk.Val,
			})
			self.sJfRenderState = sJfRenderStateElNone
			return

		case lexer.T_CLOSE_CURLY:
			self.sJfRenderState = sJfRenderStateElBegan
			self.sJfRenderElsParent = self.sJfRenderElsParent[:len(self.sJfRenderElsParent)-1]
			return
		}

		self.expected(lexer.T_CLOSE_CURLY.Pattern() + " or some element")
		return
	}
}

func (self *Parser) addJfRenderEls() {
	for _, el := range self.sJfRenderEls {
		if self.sJfRenderHasValue {
			self.addIR("items-sep")
		}
		self.sJfRenderHasValue = true

		self.addIR("obj-ini")
		self.addIR("obj-prop id")
		self.addValIR(lexer.T_VAL_INT, strconv.Itoa(el.id))
		self.addIR("items-sep")
		self.addIR("obj-prop el")
		self.addValIR(lexer.T_VAL_STR, el.kind)

		if el.idParent != 0 {
			self.addIR("items-sep")
			self.addIR("obj-prop idParent")
			self.addValIR(lexer.T_VAL_INT, strconv.Itoa(el.idParent))
		}

		if len(el.props) != 0 {
			self.addIR("items-sep")
			self.addIR("obj-prop props")
			self.addIR("obj-ini")
			for i, prop := range el.props {
				if i != 0 {
					self.addIR("items-sep")
				}
				self.addIR("obj-prop " + prop.name)
				self.addValIR(prop.kind, prop.val)
			}
			self.addIR("obj-end")
		}

		if len(el.els) != 0 {
			self.addIR("items-sep")
			self.addIR("obj-prop idEls")
			self.addIR("list-ini")
			for i, el := range el.els {
				if i != 0 {
					self.addIR("items-sep")
				}
				self.addValIR(lexer.T_VAL_INT, strconv.Itoa(el))
			}
			self.addIR("list-end")
		}

		self.addIR("obj-end")
	}

	self.sJfRenderProcessed += len(self.sJfRenderEls)
	self.sJfRenderEls = []sJfRenderEl{}
}
