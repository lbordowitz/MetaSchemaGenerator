package main

import (
	"bytes"
	"html/template"
	"os"
)

func main() {
	ms := &MetaSchema{
		SchemaName: "boxSchema",
		HclType:    "Body",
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
				Name:         "color",
				FunctionName: "Color",
				ObjectName:   "Color",
				ObjectType:   ParseExpr{},
				X:            "c",
			},
			{
				Name:         "amount",
				FunctionName: "Amount",
				ObjectName:   "Amount",
				ObjectType:   ParseExpr{},
				X:            "a",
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
		"IsExpr":         IsExpr,
		"FuncSignature":  FuncSignature,
		"ContentExpr":    ContentExpr,
	}

	tpl := template.Must(template.New("decode.tmpl").Funcs(funcMap).ParseFiles("decode.tmpl"))
	tpl.Execute(outBytes, ms)
	tpl.Execute(outBytes, cs)

	os.WriteFile("out/gen.go", outBytes.Bytes(), os.ModePerm)

}
