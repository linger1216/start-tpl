package bi

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"
)

// matchDBModelCall 判断表达式是否为 g.DB().Model(...) 调用。
func matchDBModelCall(expr ast.Expr) (*ast.CallExpr, bool) {
	call, ok := expr.(*ast.CallExpr)
	if !ok {
		return nil, false
	}
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || selector.Sel.Name != "Model" {
		return nil, false
	}
	dbCall, ok := selector.X.(*ast.CallExpr)
	if !ok {
		return nil, false
	}
	dbSelector, ok := dbCall.Fun.(*ast.SelectorExpr)
	if !ok || dbSelector.Sel.Name != "DB" {
		return nil, false
	}
	ident, ok := dbSelector.X.(*ast.Ident)
	return call, ok && ident.Name == "g"
}

// TestProductionModelsCarryRequestContext 静态检查 service/bi 生产代码:
// 所有 g.DB().Model(...) 调用都必须显式串上 .Ctx(ctx),事务内调用也不能丢 ctx。
func TestProductionModelsCarryRequestContext(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("读取目录: %v", err)
	}
	fset := token.NewFileSet()
	checkedModels := 0
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, parseErr := parser.ParseFile(fset, name, nil, 0)
		if parseErr != nil {
			t.Fatalf("解析 %s: %v", name, parseErr)
		}
		wrapped := map[token.Pos]bool{}
		ast.Inspect(file, func(node ast.Node) bool {
			selector, ok := node.(*ast.SelectorExpr)
			if !ok || selector.Sel.Name != "Ctx" {
				return true
			}
			if modelCall, matched := matchDBModelCall(selector.X); matched {
				wrapped[modelCall.Pos()] = true
			}
			return true
		})
		ast.Inspect(file, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok {
				return true
			}
			if _, matched := matchDBModelCall(call); !matched {
				return true
			}
			if !wrapped[call.Pos()] {
				position := fset.Position(call.Pos())
				t.Errorf("%s:%d 的 g.DB().Model(...) 未显式调用 .Ctx(ctx)", name, position.Line)
				return true
			}
			checkedModels++
			return true
		})
	}
	if checkedModels == 0 {
		t.Fatal("未找到任何带 .Ctx(ctx) 的 g.DB().Model(...) 调用")
	}
}
