package exitcheck

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
)

// ExitCheckAnalyzer проверяет использование panic, а также вызовы log.Fatal и os.Exit за пределами функции main пакета main.
var ExitCheckAnalyzer = &analysis.Analyzer{
	Name: "exitcheck",
	Doc:  "check for panic, and log.Fatal or os.Exit outside main.main",
	Run:  run,
}

var panicObj = types.Universe.Lookup("panic")

func run(pass *analysis.Pass) (interface{}, error) {
	isMainPkg := pass.Pkg.Name() == "main"

	for _, file := range pass.Files {
		ast.Inspect(file, func(n ast.Node) bool {
			if n == nil {
				return false
			}

			if fn, ok := n.(*ast.FuncDecl); ok && isMainPkg && fn.Recv == nil && fn.Name.Name == "main" {
				ast.Inspect(fn.Body, func(bodyNode ast.Node) bool {
					checkCall(pass, bodyNode, true)
					return true
				})
				return false
			}

			checkCall(pass, n, false)
			return true
		})
	}

	return nil, nil
}

func checkCall(pass *analysis.Pass, n ast.Node, inMainFunc bool) {
	call, ok := n.(*ast.CallExpr)
	if !ok {
		return
	}

	if ident, ok := call.Fun.(*ast.Ident); ok {
		if pass.TypesInfo.Uses[ident] == panicObj {
			pass.Reportf(call.Pos(), "using panic is forbidden")
			return
		}
	}

	if !inMainFunc {
		if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
			if fn, ok := pass.TypesInfo.Uses[sel.Sel].(*types.Func); ok && fn.Pkg() != nil {
				pkgPath := fn.Pkg().Path()
				funcName := fn.Name()

				if (pkgPath == "os" && funcName == "Exit") || (pkgPath == "log" && funcName == "Fatal") {
					pass.Reportf(call.Pos(), "calling %s.%s outside main.main is forbidden", pkgPath, funcName)
				}
			}
		}
	}
}
