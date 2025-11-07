package main

import (
	"bytes"
	"html/template"
	"os"
)

func main() {
	// The MetaSchema map's keys are the intermediate representation logical types for the schema.
	// They MUST be Title-cased in order to be usable outside of their package.
	msmap := map[string]*MetaSchema{
		"Box": {
			SchemaName: "boxSchema",
			HclType:    "Body",
			Blocks: []Field{
				{
					Name:         "crayon",
					FunctionName: "decodeCrayonBlock",
					ObjectName:   "Crayons",
					ObjectType:   ParseSlice{"Crayon"},
					X:            "cs",
				},
			},
		},
		"Crayon": {
			SchemaName: "crayonSchema",
			HclType:    "Block",
			Attributes: []Field{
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
		},
	}

	outBytes := new(bytes.Buffer)

	funcMap := template.FuncMap{
		"ObjectTypeName": ObjectTypeName,
		"Attach":         Attach,
		"IsExpr":         IsExpr,
		"FuncSignature":  FuncSignature,
		"ContentExpr":    ContentExpr,
	}

	tpl := template.Must(template.New("decode.tmpl").Funcs(funcMap).ParseFiles("decode.tmpl"))
	tpl.Execute(outBytes, msmap)

	os.WriteFile("out/gen.go", outBytes.Bytes(), os.ModePerm)

}
