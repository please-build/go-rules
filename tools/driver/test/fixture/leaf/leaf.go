// Package leaf deliberately has no imports. go/packages type-checks from source anything that
// depends on a package without export data, so only import-free packages are certain to have
// their export data read.
package leaf

// Answer is here so that importers have something to type-check against.
type Answer struct{ Value int }
