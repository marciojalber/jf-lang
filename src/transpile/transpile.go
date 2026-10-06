package transpile

import (
	"fmt"
	"strings"
)

type Transpiler struct {
	stmts     []string
	codeLines []string
}

var (
	transps = map[string]func(*Transpiler, []string){
		"mod":        fnMod,
		"struct_def": fnStructDef,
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
			fmt.Println("[No transpile implementation for `" + parts[0] + "`].")
			self.codeLines = append(self.codeLines, line)
		}
	}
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

func (self Transpiler) DebugCode() {
	fmt.Println("\nCODE:")
	fmt.Println(strings.Join(self.codeLines, "\n"))
}
