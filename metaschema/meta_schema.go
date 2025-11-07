package metaschema

import (
	"errors"
	"fmt"
)

type MetaSchema struct {
	// SchemaName is the name of the schema variable.
	// TODO we could, and should, probably derive this from MetaSchema map key
	SchemaName string

	// HclType is the sort of HCL object type this should parse from. Currently accepted values are Body and Block.
	// TODO maybe an enum?
	HclType string

	// Blocks describes the block fields of this HCL body
	Blocks []Field

	// Attributes describes the attribute fields of this HCL body
	Attributes []Field
}

type Field struct {
	// Name is the identifier name of this field. This is how it will be used in the hcl syntax.
	Name string

	// FunctionName is the name of the function that parses the HCL of this block or field.
	// Note: this is unused if the field is an attribute with an ObjectType of ParseExpr
	// TODO this should be a proper object to handle a Override or Lookup situtations
	FunctionName string

	// ObjectName is the name of this field within its MetaSchema's logical type
	ObjectName string

	// ObjectType is the type of this sub-block. It should be output of the function
	ObjectType ParseType

	// X is the temporary name of this object while it's being parsed.
	// TODO I'd rather like to get rid of this one, perhaps by literally calling it x.
	X string
}

func FuncName(hclType, logicalType string) (string, error) {
	switch hclType {
	case "Block":
		return fmt.Sprintf("decode%sBlock", logicalType), nil
	case "Body":
		return fmt.Sprintf("load%s", logicalType), nil
	}
	return "", errors.New("hcl type passed to FuncName is not Block or Body")
}

func FuncSignature(hclType, logicalType string) (string, error) {
	// We ignore error here in favor of failing later, so that the function name is appropriately provided.
	name, _ := FuncName(hclType, logicalType)

	switch hclType {
	case "Block":
		return fmt.Sprintf("%s(block *hcl.Block)", name), nil
	case "Body":
		return fmt.Sprintf("%s(body hcl.Body)", name), nil
	}
	return "", errors.New("hcl type passed to FuncSignature is not Block or Body")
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
