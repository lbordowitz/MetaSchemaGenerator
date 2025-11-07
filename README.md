This is an unfinished prototype for generating HCL schema parsers. It is intended for use in the opentofu/opentofu repo, specifically the `config` package.

You can try running `main.go`, which has an example "box of crayons" schema. It will create the `loadBox`, which can then be used in other source code. For example:

```go
package main

import (
	"os"

	"github.com/davecgh/go-spew/spew"
	"github.com/hashicorp/hcl/v2/hclparse"
)

func main() {
	bytes, _ := os.ReadFile("whatever.hcl")
	hf, _ := hclparse.NewParser().ParseHCL(bytes, "whatever.hcl")
	box, _ := loadBox(hf.Body)
	spew.Dump(box)
}
```

Where `whatever.hcl` is something like this:

```
crayon {
    color = "brown"
    amount = 4
}
crayon {
    color = "green"
    amount = 2
}
```
