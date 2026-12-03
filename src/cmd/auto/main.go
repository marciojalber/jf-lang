package main

import (
	"os"
	"strings"
	"text/template"
)

type KindGroup struct {
	Desc  string
	Kinds []Kind
}

type Kind struct {
	Name     string
	Pattern  string
	Value    string
	IsSymbol bool
	Langs    []string
}

func main() {
	groups := []KindGroup{
		{
			Desc: "With content",
			Kinds: []Kind{
				{Name: "T_IDENT"},
				{Name: "T_CMT_LINE"},
				{Name: "T_CMT_MULTILINE"},
				{Name: "T_COMP_CONST"},
				{Name: "T_INCLUDE"},
				{Name: "T_LANG_CHANGE"},
				{Name: "T_LABEL"},
				{Name: "T_PARAM"},
			},
		},
		{
			Desc: "Value types",
			Kinds: []Kind{
				{Name: "T_VAL_NIL"},
				{Name: "T_VAL_BOOL"},
				{Name: "T_VAL_STR"},
				{Name: "T_VAL_INT"},
				{Name: "T_VAL_FLOAT"},
				{Name: "T_VAL_LIST"},
				{Name: "T_VAL_LIST_BOOL"},
				{Name: "T_VAL_LIST_STR"},
				{Name: "T_VAL_LIST_INT"},
				{Name: "T_VAL_LIST_FLOAT"},
				{Name: "T_VAL_MAP"},
			},
		},
		{
			Desc: "Signs",
			Kinds: []Kind{
				{Name: "T_CMT_LINE_SQL", Pattern: "--", IsSymbol: true},
				{Name: "T_SIGN_CMT_LINE", Pattern: "//", IsSymbol: true},
				{Name: "T_SIGN_CMT_MULTILINE", Pattern: "/*", IsSymbol: true},
				{Name: "T_SIGN_CMTMULT_CLOSE", Pattern: "*/", IsSymbol: true},
				{Name: "T_SIGN_COMP_CONST", Pattern: "#", IsSymbol: true},
				{Name: "T_SIGN_LABEL", Pattern: ":", IsSymbol: true},
				{Name: "T_SIGN_STR1", Pattern: "\"", IsSymbol: true},
				{Name: "T_SIGN_STR2", Pattern: "'", IsSymbol: true},
				{Name: "T_SIGN_STR3", Pattern: "`", IsSymbol: true},
			},
		},
		{
			Desc: "Scope",
			Kinds: []Kind{
				{Name: "T_INI_MODESQL", Pattern: "@sql{", IsSymbol: true},
				{Name: "T_INI_INCLUDE", Pattern: "<:", IsSymbol: true},
				{Name: "T_END_INCLUDE", Pattern: ":>", IsSymbol: true},
				{Name: "T_OPEN_CURLY", Pattern: "{", IsSymbol: true},
				{Name: "T_CLOSE_CURLY", Pattern: "}", IsSymbol: true},
				{Name: "T_OPEN_PAREN", Pattern: "(", IsSymbol: true},
				{Name: "T_OPEN_ARGS", Pattern: "("},
				{Name: "T_CLOSE_PAREN", Pattern: ")", IsSymbol: true},
				{Name: "T_OPEN_INTEROP", Pattern: "{{", IsSymbol: true},
				{Name: "T_CLOSE_INTEROP", Pattern: "}}", IsSymbol: true},
				{Name: "T_OPEN_ATTRIB", Pattern: "@[", IsSymbol: true},
				{Name: "T_OPEN_BRACKET", Pattern: "[", IsSymbol: true},
				{Name: "T_CLOSE_BRACKET", Pattern: "]", IsSymbol: true},
			},
		},
		{
			Desc: "Comparators",
			Kinds: []Kind{
				{Name: "T_EQUAL", Pattern: "==", IsSymbol: true},
				{Name: "T_DIFF", Pattern: "!=", IsSymbol: true},
				{Name: "T_GRT", Pattern: ">", IsSymbol: true},
				{Name: "T_GRT_EQ", Pattern: ">=", IsSymbol: true},
				{Name: "T_LESS", Pattern: "<", IsSymbol: true},
				{Name: "T_LESS_EQ", Pattern: "<=", IsSymbol: true},
			},
		},
		{
			Desc: "Others",
			Kinds: []Kind{
				{Name: "T_QUESTION", Pattern: "?", IsSymbol: true},
				{Name: "T_ACCESS", Pattern: "::", IsSymbol: true},
				{Name: "T_DBL_ARROW", Pattern: "=>", IsSymbol: true},
				{Name: "T_ARROW", Pattern: "->", IsSymbol: true},
				{Name: "T_ASSIGN", Pattern: "=", IsSymbol: true},
				{Name: "T_VARIADIC", Pattern: "...", IsSymbol: true},
				{Name: "T_RANGE", Pattern: "..", IsSymbol: true},
				{Name: "T_DOT", Pattern: ".", IsSymbol: true},
				{Name: "T_SEP", Pattern: ",", IsSymbol: true},
				{Name: "T_STMT_END", Pattern: ";", IsSymbol: true},
			},
		},
		{
			Desc: "Operators",
			Kinds: []Kind{
				{Name: "T_PLUS", Pattern: "+", IsSymbol: true},
				{Name: "T_MINUS", Pattern: "-", IsSymbol: true},
				{Name: "T_MUL", Pattern: "*", IsSymbol: true},
				{Name: "T_DIV", Pattern: "/", IsSymbol: true},
				{Name: "T_REMIND", Pattern: "%", IsSymbol: true},
				{Name: "T_POW", Pattern: "**", IsSymbol: true},
			},
		},
		{
			Desc: "Keywords",
			Kinds: []Kind{
				{Name: "T_DO", Pattern: "do"},
				{Name: "T_END", Pattern: "end"},
				{Name: "T_TYPE_STR", Pattern: "str"},
				{Name: "T_TYPE_BOOL", Pattern: "bool"},
				{Name: "T_TYPE_INT", Pattern: "int"},
				{Name: "T_TYPE_FLOAT", Pattern: "float"},
				{Name: "T_EXPORT", Pattern: "export"},
				{Name: "T_RENDER", Pattern: "render"},
				{Name: "T_SET", Pattern: "set"},
			},
		},
		{
			Desc: "Exceptions",
			Kinds: []Kind{
				{Name: "T_EOL"},
				{Name: "T_INVALID", Value: "99"},
			},
		},
	}
	fsouce := "src/cmd/auto/kinds.template"
	ftarget := "src/lexer/kinds.go"

	t, err := template.ParseFiles(fsouce)
	if err != nil {
		panic(err.Error())
	}

	w, err := os.OpenFile(ftarget, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0666)
	if err != nil {
		panic(err.Error())
	}

	data := struct {
		Groups       []KindGroup
		SymbSize1    []string
		SymbSize2    []string
		SymbSize3    []string
		SymbSize4    []string
		SymbSize5    []string
		Vals         [][2]string
		Keywords     [][2]string
		ScopeClosers [][2]string
	}{
		Groups:    groups,
		SymbSize1: []string{},
		SymbSize2: []string{},
		SymbSize3: []string{},
		SymbSize4: []string{},
		SymbSize5: []string{},
		Vals:      [][2]string{},
		Keywords:  [][2]string{},
		ScopeClosers: [][2]string{
			{"T_INI_MODESQL", "T_CLOSE_CURLY"},
			{"T_OPEN_ARGS", "T_CLOSE_PAREN"},
			{"T_OPEN_PAREN", "T_CLOSE_PAREN"},
			{"T_OPEN_CURLY", "T_CLOSE_CURLY"},
			{"T_OPEN_ATTRIB, T_OPEN_BRACKET", "T_CLOSE_BRACKET"},
			{"T_OPEN_INTEROP", "T_CLOSE_INTEROP"},
			{"T_DO", "T_END"},
		},
	}

	for group := range groups {
		for _, kind := range groups[group].Kinds {
			if !kind.IsSymbol {
				continue
			}

			switch len(kind.Pattern) {
			case 5:
				data.SymbSize5 = append(data.SymbSize5, kind.Name)
			case 4:
				data.SymbSize4 = append(data.SymbSize4, kind.Name)
			case 3:
				data.SymbSize3 = append(data.SymbSize3, kind.Name)
			case 2:
				data.SymbSize2 = append(data.SymbSize2, kind.Name)
			case 1:
				data.SymbSize1 = append(data.SymbSize1, kind.Name)
			}
		}

		if groups[group].Desc == "Value types" {
			for _, kind := range groups[group].Kinds {
				name := strings.ToLower(kind.Name[6:])
				if name == "list" {
					name += "_nil"
				}
				if strings.HasPrefix(name, "list") {
					name = "list[" + name[5:] + "]"
				}
				data.Vals = append(data.Vals, [2]string{
					kind.Name, name,
				})
			}
		}

		if groups[group].Desc == "Keywords" {
			for _, kind := range groups[group].Kinds {
				data.Keywords = append(data.Keywords, [2]string{
					kind.Pattern, kind.Name,
				})
			}
		}
	}

	t.Execute(w, data)
}
