//go:build bundled_ast

package source

import _ "embed"

//go:embed runtime/node.gz
var nodeAsset []byte

//go:embed runtime/typescript.js.gz
var compilerAsset []byte

func init() {
	embeddedNode = nodeAsset
	embeddedCompiler = compilerAsset
}
