package main

import (
	"bytes"
	"html/template"
	"os"
)

type MetaSchema struct {
	SchemaName string
	FuncName   string
	HclType    string
	ReturnType string
	Blocks     []Block
	Attributes []Attribute
	secret     string
}

func Secret(m MetaSchema) string {
	return m.secret
}

type Block struct {
	Name         string
	FunctionName string
	ObjectName   string
	ObjectType   string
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

func main() {
	ms := &MetaSchema{
		SchemaName: "boxSchema",
		FuncName:   "Box",
		HclType:    "Block",
		ReturnType: "Box",
		secret:     "sup",
		Blocks: []Block{
			{
				Name:         "crayon",
				FunctionName: "decodeCrayonBlock",
				ObjectName:   "Crayons",
				ObjectType:   "[]*Crayon",
				X:            "cs",
			},
		},
	}
	cs := &MetaSchema{
		SchemaName: "crayonSchema",
		FuncName:   "Crayon",
		HclType:    "Block",
		ReturnType: "Crayon",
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
		"heya": Secret,
	}

	tpl := template.Must(template.New("decode.tmpl").Funcs(funcMap).ParseFiles("decode.tmpl"))
	tpl.Execute(outBytes, ms)
	tpl.Execute(outBytes, cs)

	os.WriteFile("out/gen.go", outBytes.Bytes(), os.ModePerm)

}
