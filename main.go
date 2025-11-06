package main

import (
	"bytes"
	"errors"
	"fmt"
	"html/template"
	"os"
)

type MetaSchema struct {
	SchemaName string
	FuncName   string
	HclType    string
	IRType     string
	Blocks     []Block
	Attributes []Attribute
}

type Block struct {
	Name         string
	FunctionName string
	ObjectName   string
	ObjectType   ParseType
	X            string
}

// TODO specific attribute stuff I guess???
// And add attribute-specific stuff to the template.
type Attribute struct {
	Name         string
	FunctionName string
	ObjectName   string
	ObjectType   string
	X            string
}

type ParseType interface {
	parseTypeSigil()
}

// ParseObj is a ParseType
type ParseObj struct {
	ObjName string
}

func (po ParseObj) parseTypeSigil() {}

// ParseSlice is a ParseType
type ParseSlice struct {
	SliceTypeName string
}

func (ps ParseSlice) parseTypeSigil() {}

func ObjectTypeName(pt ParseType) (string, error) {
	switch typ := pt.(type) {
	case ParseSlice:
		return "[]*" + typ.SliceTypeName, nil
	case ParseObj:
		return "*" + typ.ObjName, nil
	}
	return "", errors.New("data passed to ObjectTypeName is not a ParseType")
}

func Attach(pt ParseType, objName, x string) (string, error) {
	switch pt.(type) {
	case ParseSlice:
		return fmt.Sprintf("out.%s = append(out.%s, %s)", objName, objName, x), nil
	case ParseObj:
		return fmt.Sprintf("out.%s = %s", objName, x), nil
	}
	return "", errors.New("data passed to ObjectTypeName is not a ParseType")
}

func main() {
	ms := &MetaSchema{
		SchemaName: "boxSchema",
		FuncName:   "Box",
		HclType:    "Block",
		IRType:     "Box",
		Blocks: []Block{
			{
				Name:         "crayon",
				FunctionName: "decodeCrayonBlock",
				ObjectName:   "Crayons",
				ObjectType:   ParseSlice{"Crayon"},
				X:            "cs",
			},
		},
	}
	cs := &MetaSchema{
		SchemaName: "crayonSchema",
		HclType:    "Block",
		IRType:     "Crayon",
		Attributes: []Attribute{
			{
				Name:         "crayon",
				FunctionName: "Crayons",
				ObjectName:   "Crayons",
				ObjectType:   "Crayon",
				X:            "cs",
			},
		},
	}

	outBytes := new(bytes.Buffer)

	outBytes.Write([]byte(`package main

import "github.com/hashicorp/hcl/v2"
`))

	funcMap := template.FuncMap{
		"ObjectTypeName": ObjectTypeName,
		"Attach":         Attach,
	}

	tpl := template.Must(template.New("decode.tmpl").Funcs(funcMap).ParseFiles("decode.tmpl"))
	tpl.Execute(outBytes, ms)
	tpl.Execute(outBytes, cs)

	os.WriteFile("out/gen.go", outBytes.Bytes(), os.ModePerm)

}
