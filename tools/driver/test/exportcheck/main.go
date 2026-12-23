// Package main loads packages through GOPACKAGESDRIVER and checks that all their export data is readable.
package main

import (
	"fmt"
	"go/token"
	"go/types"
	"log"
	"os"

	"golang.org/x/tools/go/gcexportdata"
	"golang.org/x/tools/go/packages"
)

func main() {
	pkgs, err := packages.Load(&packages.Config{
		Mode: packages.NeedName | packages.NeedFiles | packages.NeedImports | packages.NeedDeps | packages.NeedExportFile,
	}, os.Args[1:]...)
	if err != nil {
		log.Fatalf("Failed to load packages: %s", err)
	} else if len(pkgs) == 0 {
		log.Fatal("No packages loaded")
	}
	checked, failed := 0, 0
	packages.Visit(pkgs, nil, func(pkg *packages.Package) {
		if pkg.PkgPath == "unsafe" {
			return // Has no export data
		}
		checked++
		if err := check(pkg); err != nil {
			failed++
			log.Printf("%s: %s", pkg.ID, err)
		}
	})
	if failed > 0 {
		log.Fatalf("%d of %d packages have bad export data", failed, checked)
	}
	fmt.Printf("Read export data for %d packages\n", checked)
}

func check(pkg *packages.Package) error {
	if len(pkg.Errors) > 0 {
		return pkg.Errors[0]
	}
	f, err := os.Open(pkg.ExportFile)
	if err != nil {
		return err
	}
	defer f.Close()
	r, err := gcexportdata.NewReader(f)
	if err != nil {
		return err
	}
	_, err = gcexportdata.Read(r, token.NewFileSet(), map[string]*types.Package{}, pkg.PkgPath)
	return err
}
