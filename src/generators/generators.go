package generators

import (
	"github.com/marciojalber/dml4/src/basegen"
	"github.com/marciojalber/dml4/src/generators/data/jsongen"
)

type DataGenType uint8

const (
	DataGenJson DataGenType = iota
)

var (
	DataGen = []*basegen.DataGenerator{
		&jsongen.DataGen{},
	}

	DatCodeGen = []*basegen.DatCodeGenerator{
		&gogen.DataGen{},
	}
)
