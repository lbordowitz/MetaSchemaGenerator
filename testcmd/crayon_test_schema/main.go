package main

import (
	"fmt"
	"generator/metaschema"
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

	fgi := metaschema.FileGenInfo{
		PackageName: "crayon_test_out",
		SchemaMap:   msmap,
	}
	b, err := metaschema.GenerateSchema(fgi)
	if err != nil {
		fmt.Printf("encountered error: %v", err)
		return
	}

	os.WriteFile("crayon_test_out/gen.go", b, os.ModePerm)
}
