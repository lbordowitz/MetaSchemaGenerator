package metaschema

import (
	"errors"
	"fmt"
)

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
