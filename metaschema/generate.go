package metaschema

import (
	"bytes"
	_ "embed"
	"text/template"
)

//go:embed decode.go.tmpl
var decodeTemplate string

type FileGenInfo struct {
	PackageName string
	SchemaMap   map[string]*MetaSchema
}

func GenerateSchema(fgi FileGenInfo) ([]byte, error) {
	outBytes := new(bytes.Buffer)

	funcMap := template.FuncMap{
		"ObjectTypeName": ObjectTypeName,
		"Attach":         Attach,
		"IsExpr":         IsExpr,
		"FuncSignature":  FuncSignature,
		"ContentExpr":    ContentExpr,
	}

	tpl := template.Must(template.New("decode.go.tmpl").Funcs(funcMap).Parse(decodeTemplate))
	err := tpl.Execute(outBytes, fgi)

	return outBytes.Bytes(), err
}
