//go:generate go run ./testcmd/crayon_test_schema
package main

import (
	"generator/crayon_test_out"
	"os"
	"testing"

	"github.com/hashicorp/hcl/v2/hclparse"
)

func TestCrayon(t *testing.T) {
	bytes, _ := os.ReadFile("crayon_test_data/whatever.hcl")
	hf, _ := hclparse.NewParser().ParseHCL(bytes, "crayon_test_data/whatever.hcl")
	box, _ := crayon_test_out.LoadBox(hf.Body)

	if len(box.Crayons) != 2 {
		t.Errorf("expected 2 crayons in the box")
	}
}
