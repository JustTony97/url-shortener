package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"go/ast"
	"go/format"
	"log"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"golang.org/x/tools/go/packages"
)

//go:embed reset.tmpl
var resetTmplText string

var resetTmpl = template.Must(template.New("reset").Parse(resetTmplText))

type fieldData struct {
	Name       string
	IsPtr      bool
	IsResetter bool
	Target     string
	Action     string
}

type structData struct {
	Name   string
	Fields []fieldData
}

type fileData struct {
	Package string
	Structs []structData
}

func main() {
	cfg := &packages.Config{
		Mode: packages.NeedName | packages.NeedFiles | packages.NeedSyntax,
	}
	pkgs, err := packages.Load(cfg, "./...")
	if err != nil {
		log.Fatal(err)
	}

	for _, pkg := range pkgs {
		if len(pkg.GoFiles) == 0 {
			continue
		}

		var structs []structData

		for _, file := range pkg.Syntax {
			if strings.HasSuffix(pkg.Fset.File(file.Pos()).Name(), "reset.gen.go") {
				continue
			}

			for _, decl := range file.Decls {
				gen, ok := decl.(*ast.GenDecl)
				if !ok {
					continue
				}
				for _, spec := range gen.Specs {
					ts, ok := spec.(*ast.TypeSpec)
					if !ok {
						continue
					}
					st, isStruct := ts.Type.(*ast.StructType)
					if !isStruct || !hasMarker(gen.Doc, ts.Doc) {
						continue
					}

					var fields []fieldData
					for _, field := range st.Fields.List {
						for _, name := range field.Names {
							fd, ok := parseField("r."+name.Name, field.Type, false)
							if ok {
								fields = append(fields, fd)
							}
						}
					}

					structs = append(structs, structData{
						Name:   ts.Name.Name,
						Fields: fields,
					})
				}
			}
		}

		if len(structs) > 0 {
			var buf bytes.Buffer
			err = resetTmpl.Execute(&buf, fileData{
				Package: pkg.Name,
				Structs: structs,
			})
			if err != nil {
				log.Fatalf("failed to execute template for %s: %v", pkg.Name, err)
			}

			formatted, err := format.Source(buf.Bytes())
			if err != nil {
				log.Fatalf("failed to format generated code for %s: %v", pkg.Name, err)
			}

			outPath := filepath.Join(filepath.Dir(pkg.GoFiles[0]), "reset.gen.go")
			err = os.WriteFile(outPath, formatted, 0644)
			if err != nil {
				log.Fatalf("failed to write %s: %v", outPath, err)
			}
		}
	}
}

func hasMarker(groups ...*ast.CommentGroup) bool {
	for _, g := range groups {
		if g != nil && strings.Contains(g.Text(), "generate:reset") {
			return true
		}
	}
	return false
}

func parseField(expr string, t ast.Expr, ptr bool) (fieldData, bool) {
	switch v := t.(type) {
	case *ast.StarExpr:
		return parseField(expr, v.X, true)
	case *ast.ArrayType:
		if v.Len != nil {
			return fieldData{}, false
		}
		action := fmt.Sprintf("%s = %s[:0]", expr, expr)
		if ptr {
			action = fmt.Sprintf("*%s = (*%s)[:0]", expr, expr)
		}
		return fieldData{
			Name:   expr,
			IsPtr:  ptr,
			Action: action,
		}, true
	case *ast.MapType:
		action := fmt.Sprintf("clear(%s)", expr)
		if ptr {
			action = fmt.Sprintf("clear(*%s)", expr)
		}
		return fieldData{
			Name:   expr,
			IsPtr:  ptr,
			Action: action,
		}, true
	case *ast.Ident:
		zero := ""
		switch v.Name {
		case "bool":
			zero = "false"
		case "string":
			zero = `""`
		case "int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64", "uintptr", "byte", "rune", "float32", "float64":
			zero = "0"
		}
		if zero != "" {
			action := fmt.Sprintf("%s = %s", expr, zero)
			if ptr {
				action = fmt.Sprintf("*%s = %s", expr, zero)
			}
			return fieldData{
				Name:   expr,
				IsPtr:  ptr,
				Action: action,
			}, true
		}
	case *ast.SelectorExpr:
	default:
		return fieldData{}, false
	}

	target := expr
	if !ptr {
		target = "&" + expr
	}
	return fieldData{
		Name:       expr,
		IsPtr:      ptr,
		IsResetter: true,
		Target:     target,
	}, true
}
