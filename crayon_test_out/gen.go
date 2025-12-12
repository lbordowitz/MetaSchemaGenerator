// GENERATED FILE, DO NOT EDIT!
package crayon_test_out

import "github.com/hashicorp/hcl/v2"

type Box struct {
	Crayons []*Crayon
}

var boxSchema = &hcl.BodySchema{
	Blocks: []hcl.BlockHeaderSchema{
		{
			Type: "crayon",
		},
	},
	Attributes: []hcl.AttributeSchema{
	},
}

func LoadBox(body hcl.Body) (*Box, hcl.Diagnostics) {
	var diags hcl.Diagnostics

	content, moreDiags := body.Content(boxSchema)
	diags = append(diags, moreDiags...)

	out := &Box{
	}



	for _, block := range content.Blocks {
		switch block.Type {
		case "crayon":
			cs, csDiags := decodeCrayonBlock(block)
			diags = append(diags, csDiags...)
			if !csDiags.HasErrors() {
				out.Crayons = append(out.Crayons, cs)
			}
		}
	}

	return out, diags
}

type Crayon struct {
	Color hcl.Expression
	Amount hcl.Expression
}

var crayonSchema = &hcl.BodySchema{
	Blocks: []hcl.BlockHeaderSchema{
	},
	Attributes: []hcl.AttributeSchema{
		{Name: "color"},
		{Name: "amount"},
	},
}

func decodeCrayonBlock(block *hcl.Block) (*Crayon, hcl.Diagnostics) {
	var diags hcl.Diagnostics

	content, moreDiags := block.Body.Content(crayonSchema)
	diags = append(diags, moreDiags...)

	out := &Crayon{
	}

	if attr, exists := content.Attributes["color"]; exists {
		out.Color = attr.Expr
	}
	if attr, exists := content.Attributes["amount"]; exists {
		out.Amount = attr.Expr
	}


	return out, diags
}
