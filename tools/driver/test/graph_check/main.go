// Package main loads packages via go/packages and fails if anything in the dependency graph has
// errors. Checking only the root packages isn't enough; a dependency that fails to load leaves
// them with incomplete types but no errors of their own.
package main

import (
	"log"
	"os"

	"golang.org/x/tools/go/packages"
)

func main() {
	log.SetFlags(0)
	const types = packages.NeedName | packages.NeedFiles | packages.NeedCompiledGoFiles |
		packages.NeedImports | packages.NeedTypes | packages.NeedTypesSizes
	const syntax = types | packages.NeedSyntax | packages.NeedTypesInfo

	failed := false
	for _, mode := range []struct {
		name string
		mode packages.LoadMode
	}{
		{"types", types},
		{"syntax", syntax},
		{"syntax with deps", syntax | packages.NeedDeps},
	} {
		pkgs, err := packages.Load(&packages.Config{Mode: mode.mode}, os.Args[1:]...)
		if err != nil {
			log.Fatalf("%s: failed to load packages: %s", mode.name, err)
		} else if len(pkgs) == 0 {
			log.Fatalf("%s: no packages loaded", mode.name)
		}
		visited := 0
		packages.Visit(pkgs, nil, func(pkg *packages.Package) {
			visited++
			for _, err := range pkg.Errors {
				log.Printf("%s: %s: %s", mode.name, pkg.ID, err)
				failed = true
			}
			if pkg.IllTyped {
				log.Printf("%s: %s is ill-typed", mode.name, pkg.ID)
				failed = true
			}
		})
		log.Printf("%s: checked %d packages", mode.name, visited)
	}
	if failed {
		os.Exit(1)
	}
}
