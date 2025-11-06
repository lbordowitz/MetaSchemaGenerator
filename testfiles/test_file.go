package whatever

import "github.com/opentofu/hcl/v2"

type SimpleGuy struct {
	Simple AnotherType
}

var simpleGuySchema = &hcl.BodySchema{
	Blocks: []hcl.BlockHeaderSchema{
		{
			Type: "simple",
		},
	},
}

func decodeSimpleGuyBlock(block *hcl.Block) (*SimpleGuy, hcl.Diagnostics) {
	var diags hcl.Diagnostics

	content, moreDiags := block.Body.Content(simpleGuySchema)
	diags = append(diags, moreDiags...)

	out := &SimpleGuy{}

	for _, block := range content.Blocks {
		switch block.Type {
		case "simple":
			s, sDiags := decodeAnotherType(block)
			diags = append(diags, sDiags...)
			if !sDiags.HasErrors() {
				out.Simple = s
			}
		}
	}

	return out, diags
}
