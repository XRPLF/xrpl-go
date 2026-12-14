package main

import "errors"

var (
	// errUnexpectedArgs is returned when unexpected positional arguments are passed.
	errUnexpectedArgs = errors.New("unexpected positional arguments")
	// errMissingOutputPath is returned when -out is empty.
	errMissingOutputPath = errors.New("output path (-out) is required")
	// errInvalidOutputPath is returned when -out is not a plain .go file name.
	errInvalidOutputPath = errors.New("output path (-out) must be a plain .go file name without directories")
	// errOutputNotGenerated is returned when an existing output file does not carry this generator's header.
	errOutputNotGenerated = errors.New("refusing to overwrite existing non-generated file")
	// errNoSourceFiles is returned when the target directory contains no non-generated Go files.
	errNoSourceFiles = errors.New("no non-generated Go source files found")
	// errMixedPackages is returned when the target directory contains multiple Go package names.
	errMixedPackages = errors.New("multiple package names found in target directory")
	// errNoMatchingStructs is returned when no eligible structs have CurrencyAmount fields.
	errNoMatchingStructs = errors.New("no structs with types.CurrencyAmount fields found")
	// errUnsupportedEmbeddedType is returned when a generated struct embeds a type that may promote UnmarshalJSON.
	errUnsupportedEmbeddedType = errors.New("unsupported embedded type on generated struct")
)
