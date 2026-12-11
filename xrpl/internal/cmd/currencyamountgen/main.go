// Command currencyamountgen generates UnmarshalJSON methods for structs with
// types.CurrencyAmount interface fields in a Go package.
//
// Because types.CurrencyAmount is an interface, encoding/json cannot decode
// into it directly. Running this generator via go:generate keeps every struct
// on a single, consistent decoding pattern without reflection at runtime:
//
//	//go:generate go run ../internal/cmd/currencyamountgen -skip-prefix=XChain -out=zz_currency_amount_unmarshal_gen.go
//
// Structs that already define a handwritten UnmarshalJSON method in a
// non-generated file (for example Offer, which also normalizes DomainID) are
// skipped automatically.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "currencyamountgen: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("currencyamountgen", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	dir := fs.String("dir", ".", "directory containing the target Go package")
	out := fs.String("out", "", "output file name relative to -dir")
	skip := fs.String("skip", "", "comma-separated exact struct names to skip")
	skipPrefix := fs.String("skip-prefix", "", "comma-separated struct name prefixes to skip")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fs.SetOutput(stdout)
			fs.Usage()
			return nil
		}
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("%w: %v", errUnexpectedArgs, fs.Args())
	}
	outName, err := validateOutputFileName(*out)
	if err != nil {
		return err
	}

	cfg := config{
		dir:          filepath.Clean(*dir),
		outFile:      outName,
		skipNames:    splitCSV(*skip),
		skipPrefixes: splitCSV(*skipPrefix),
	}

	outPath := filepath.Join(cfg.dir, cfg.outFile)
	if err := ensureSafeOverwrite(outPath); err != nil {
		return err
	}

	src, err := generate(cfg)
	if err != nil {
		return err
	}

	// #nosec G304,G306 -- outPath is validated to be a plain .go file inside -dir and generated source files must be readable.
	if err := os.WriteFile(outPath, src, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", outPath, err)
	}
	return nil
}

func validateOutputFileName(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	if name == "" {
		return "", errMissingOutputPath
	}
	if strings.HasPrefix(name, ".") || strings.ContainsAny(name, `/\`) || !strings.HasSuffix(name, ".go") {
		return "", fmt.Errorf("%w: %q", errInvalidOutputPath, raw)
	}
	return name, nil
}

func ensureSafeOverwrite(outPath string) error {
	// #nosec G304 -- outPath is validated to be a plain .go file inside -dir.
	existing, err := os.ReadFile(outPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("read existing %s: %w", outPath, err)
	}
	firstLine, _, _ := bytes.Cut(existing, []byte("\n"))
	firstLine = bytes.TrimSuffix(firstLine, []byte("\r"))
	if !bytes.Equal(firstLine, []byte(generatedHeader)) {
		return fmt.Errorf("%w: %s", errOutputNotGenerated, outPath)
	}
	return nil
}

func splitCSV(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	var out []string
	for part := range strings.SplitSeq(raw, ",") {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
