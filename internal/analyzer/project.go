package analyzer

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
)

type ParsedFunction struct {
	Name string
	File string
	Decl *ast.FuncDecl
}

type Project struct {
	Functions map[string]ParsedFunction
	Structs   map[string]ParsedStruct
}

type ParsedStruct struct {
	Name string
	File string
	Decl *ast.StructType
}

func NewProject() *Project {
	return &Project{
		Functions: make(map[string]ParsedFunction),
		Structs:   make(map[string]ParsedStruct),
	}
}

func (p *Project) Scan(root string) error {
	return filepath.Walk(root, func(
		path string,
		info os.FileInfo,
		err error,
	) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		if filepath.Ext(path) != ".go" {
			return nil
		}

		return p.scanFile(path)
	})
}

func (p *Project) scanFile(filename string) error {
	fset := token.NewFileSet()

	file, err := parser.ParseFile(
		fset,
		filename,
		nil,
		0,
	)
	if err != nil {
		return err
	}

	for _, decl := range file.Decls {
		// Function
		if fn, ok := decl.(*ast.FuncDecl); ok {
			p.Functions[fn.Name.Name] = ParsedFunction{
				Name: fn.Name.Name,
				File: filename,
				Decl: fn,
			}

			continue
		}

		// Type declaration
		genDecl, ok := decl.(*ast.GenDecl)
		if !ok || genDecl.Tok != token.TYPE {
			continue
		}

		for _, spec := range genDecl.Specs {
			typeSpec, ok := spec.(*ast.TypeSpec)
			if !ok {
				continue
			}

			if _, ok := typeSpec.Type.(*ast.StructType); !ok {
				continue
			}

			structType, ok := typeSpec.Type.(*ast.StructType)
			if !ok {
				continue
			}

			p.Structs[typeSpec.Name.Name] = ParsedStruct{
				Name: typeSpec.Name.Name,
				File: filename,
				Decl: structType,
			}
		}
	}

	return nil
}
