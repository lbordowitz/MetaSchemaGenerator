package main

import (
	"html/template"
	"os"
)

type MetaSchema struct {
	SchemaName string
	FuncName   string
	HclType    string
	ReturnType string
	Blocks     []Block
}

type Block struct {
	Name         string
	FunctionName string
	ObjectName   string
	ObjectType   string
	X            string
}

func main() {
	ms := &MetaSchema{
		SchemaName: "simpleGuySchema",
		FuncName:   "SimpleGuy",
		HclType:    "Block",
		ReturnType: "SimpleGuy",
		Blocks: []Block{
			{
				Name:         "simple",
				FunctionName: "decodeAnotherType",
				ObjectName:   "Simple",
				ObjectType:   "AnotherType",
				X:            "s",
			},
		},
	}

	tpl := template.Must(template.ParseFiles("decode.tmpl"))
	tpl.Execute(os.Stdout, ms)
}
