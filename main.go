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

type Attribute struct {
	Name         string
	FunctionName string
	ObjectName   string
	ObjectType   ParseType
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

// ParseExpr is a ParseType
type ParseExpr struct{}

func (ps ParseExpr) parseTypeSigil() {}

// ParseExpr is a ParseType
type ParseTraversal struct{}

func (ps ParseTraversal) parseTypeSigil() {}

// TODO add map
// TODO make more recursive
func ObjectTypeName(pt ParseType) (string, error) {
	switch typ := pt.(type) {
	case ParseSlice:
		return "[]*" + typ.SliceTypeName, nil
	case ParseObj:
		return "*" + typ.ObjName, nil
	case ParseExpr:
		return "hcl.Expression", nil
	case ParseTraversal:
		return "hcl.Traversal", nil
	}
	return "", errors.New("data passed to ObjectTypeName is not a ParseType")
}

func IsExpr(pt ParseType) bool {
	_, ok := pt.(ParseExpr)
	return ok
}

func Attach(pt ParseType, objName, x string) (string, error) {
	switch pt.(type) {
	case ParseSlice:
		return fmt.Sprintf("out.%s = append(out.%s, %s)", objName, objName, x), nil
	case ParseObj, ParseExpr:
		return fmt.Sprintf("out.%s = %s", objName, x), nil
	}
	return "", errors.New("data passed to ObjectTypeName is not a ParseType")
}

func FuncSignature(hclType, logicalType string) (string, error) {
	switch hclType {
	case "Block":
		return fmt.Sprintf("decode%sBlock(block *hcl.Block)", logicalType), nil
	case "Body":
		return fmt.Sprintf("load%s(body hcl.Body)", logicalType), nil
	}
	return "", errors.New("hcl type passed to ContentExpr is not Block or Body")
}

func ContentExpr(hclType, schemaName string) (string, error) {
	switch hclType {
	case "Block":
		return fmt.Sprintf("block.Body.Content(%s)", schemaName), nil
	case "Body":
		return fmt.Sprintf("body.Content(%s)", schemaName), nil
	}
	return "", errors.New("hcl type passed to ContentExpr is not Block or Body")
}

func main() {
	ms := &MetaSchema{
		SchemaName: "boxSchema",
		FuncName:   "Box",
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
