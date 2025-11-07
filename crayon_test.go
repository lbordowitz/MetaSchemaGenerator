package main

import (
	"generator/metaschema"
	"testing"
)

func TestCrayon(t *testing.T) {
	crayonSchemaMap := map[string]*metaschema.MetaSchema{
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

	metaschema.GenerateSchema(crayonSchemaMap)
}
