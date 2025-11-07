package metaschema

import (
	"bytes"
	_ "embed"
	"text/template"
)

//go:embed decode.tmpl
var decodeTemplate string

func GenerateSchema(msmap map[string]*MetaSchema) ([]byte, error) {
	outBytes := new(bytes.Buffer)

	funcMap := template.FuncMap{
		"ObjectTypeName": ObjectTypeName,
		"Attach":         Attach,
		"IsExpr":         IsExpr,
		"FuncSignature":  FuncSignature,
		"ContentExpr":    ContentExpr,
	}

	tpl := template.Must(template.New("decode.tmpl").Funcs(funcMap).Parse(decodeTemplate))
	err := tpl.Execute(outBytes, msmap)

	return outBytes.Bytes(), err
}
