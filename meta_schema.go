package main

import (
	"errors"
	"fmt"
)

type MetaSchema struct {
	SchemaName string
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
