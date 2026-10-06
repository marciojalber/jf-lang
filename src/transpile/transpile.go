package transpile

import (
	"fmt"
	"strconv"
	"strings"
)

type Transpiler struct {
	stmts     []string
	codeLines []string
}

var (
	transps = map[string]func(*Transpiler, []string){
		"mod":              fnMod,
		"struct_def":       fnStructDef,
		"struct_prop_add":  fnStructPropAdd,
		"struct_end":       fnStructEnd,
		"struct_ini":       fnStructIni,
		"struct_prop_info": fnStructPropInfo,
	}
)

func NewTranspiler(stmts []string) Transpiler {
	return Transpiler{
		stmts: stmts,
	}
}

func (self *Transpiler) Transpile() {
	for _, line := range self.stmts {
		parts := strings.Split(line, " ")

		if fn, ok := transps[parts[0]]; ok {
			if len(parts) == 0 {
				fn(self, []string{})
			} else {
				fn(self, parts[1:])
			}
		} else {
			fmt.Println("[No transpile support for `" + parts[0] + "`]")
			self.codeLines = append(self.codeLines, line)
		}
	}
}

func (self *Transpiler) realType(typ string) string {
	switch typ {
	case "str":
		return "string"
	case "decimal":
		return "float64"
	}

	return "[UNKOWN TYPE " + typ + "]"
}

func (self *Transpiler) addLine(line string) {
	self.codeLines = append(self.codeLines, line)
}

func fnMod(self *Transpiler, args []string) {
	self.addLine("package " + args[0] + "\n")
}

func fnStructDef(self *Transpiler, args []string) {
	self.addLine("type " + args[0] + " struct {")
}

func fnStructEnd(self *Transpiler, args []string) {
	self.addLine("}\n")
}

func fnStructPropAdd(self *Transpiler, args []string) {
	self.addLine("    " + args[0] + " " + self.realType(args[1]))
}

func fnStructIni(self *Transpiler, args []string) {
	self.addLine("var " + args[0] + args[1] + " = " + args[0] + "{")
}

func fnStructPropInfo(self *Transpiler, args []string) {
	field := args[0]

	typ := args[1]
	if typ == "0" {
		self.addLine("    " + field + ": " + args[2] + ",")
		return
	}

	if len(args) == 3 {
		self.addLine("    " + field + ": \"\",")
		return
	}

	text := args[2:]
	b := make([]byte, len(text))

	for i, p := range text {
		n, err := strconv.Atoi(p)
		if err != nil {
			panic(err)
		}

		b[i] = byte(n)
	}
	self.addLine("    " + field + ": \"" + string(b) + "\",")
}

func (self Transpiler) DebugCode() {
	fmt.Println("\nCODE:")
	fmt.Println(strings.Join(self.codeLines, "\n"))
}
