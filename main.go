package main

import (
	"bytes"
	"fmt"
	"generator/metaschema"
	"html/template"
	"os"
)

func main() {
	// The MetaSchema map's keys are the intermediate representation logical types for the schema.
	// They MUST be Title-cased in order to be usable outside of their package.
	msmap := map[string]*metaschema.MetaSchema{
		"Box": {
			SchemaName: "boxSchema",
			HclType:    "Body",
			Blocks: []metaschema.Field{
				{
					Name:         "crayon",
					FunctionName: "decodeCrayonBlock",
					ObjectName:   "Crayons",
					ObjectType:   metaschema.ParseSlice{SliceTypeName: "Crayon"},
					X:            "cs",
				},
			},
		},
		"Crayon": {
			SchemaName: "crayonSchema",
			HclType:    "Block",
			Attributes: []metaschema.Field{
				{
					Name:         "color",
					FunctionName: "Color",
					ObjectName:   "Color",
					ObjectType:   metaschema.ParseExpr{},
					X:            "c",
				},
				{
					Name:         "amount",
					FunctionName: "Amount",
					ObjectName:   "Amount",
					ObjectType:   metaschema.ParseExpr{},
					X:            "a",
				},
			},
		},
	}

	b, err := GenerateSchema(msmap)
	if err != nil {
		fmt.Printf("encountered error: %v", err)
		return
	}

	os.WriteFile("out/gen.go", b, os.ModePerm)
}

func GenerateSchema(msmap map[string]*metaschema.MetaSchema) ([]byte, error) {
	outBytes := new(bytes.Buffer)

	funcMap := template.FuncMap{
		"ObjectTypeName": metaschema.ObjectTypeName,
		"Attach":         metaschema.Attach,
		"IsExpr":         metaschema.IsExpr,
		"FuncSignature":  metaschema.FuncSignature,
		"ContentExpr":    metaschema.ContentExpr,
	}

	tpl := template.Must(template.New("decode.tmpl").Funcs(funcMap).ParseFiles("decode.tmpl"))
	err := tpl.Execute(outBytes, msmap)

	return outBytes.Bytes(), err
}
