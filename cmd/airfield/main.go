// Command airfield prepares and validates community panorama folders.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"example.com/rcsim/internal/photo"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	usage := fmt.Errorf("usage: airfield import [options] image.jpg airfields/photo-id | check [directory] | refresh airfields/photo-id")
	if len(args) == 0 {
		return usage
	}
	switch args[0] {
	case "import":
		var f photo.Field
		fs := flag.NewFlagSet("import", flag.ContinueOnError)
		fs.StringVar(&f.Name, "name", "", "display name")
		fs.StringVar(&f.Author, "author", "", "photographer credit")
		fs.StringVar(&f.License, "license", "private", "private, or CC-BY-4.0 or CC0-1.0 for a contributed field")
		fs.Float64Var(&f.Center, "center", 50, "runway midpoint as percent from left")
		fs.Float64Var(&f.Tilt, "horizon", 0, "horizon below image midpoint in degrees")
		fs.Float64Var(&f.Height, "height", 1.65, "camera height in metres")
		fs.BoolVar(&f.Overlay, "overlay", false, "draw synthetic runway for alignment")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		if fs.NArg() != 2 {
			return usage
		}
		return photo.Import(fs.Arg(1), fs.Arg(0), f)
	case "refresh":
		if len(args) != 2 {
			return usage
		}
		return photo.Check(args[1], true)
	case "check":
		if len(args) == 2 {
			return photo.Check(args[1], false)
		}
		if len(args) != 1 {
			return usage
		}
		entries, err := os.ReadDir("airfields")
		if err != nil {
			return err
		}
		for _, entry := range entries {
			if entry.Name() == "README.md" && entry.Type().IsRegular() {
				continue
			}
			dir := filepath.Join("airfields", entry.Name())
			f, err := photo.Manifest(dir)
			if err != nil {
				return err
			}
			if err := contributedLicense(f.License); err != nil {
				return fmt.Errorf("%s: %w", dir, err)
			}
			if err := photo.Check(dir, false); err != nil {
				return fmt.Errorf("%s: %w", dir, err)
			}
			fmt.Println("Verified", dir)
		}
		return nil
	}
	return usage
}

// Contributed photographs must allow commercial use and changes such as the
// generated preview, so only CC BY 4.0 and CC0 1.0 are accepted. See
// airfields/README.md and CLA.md.
var contributedLicenses = []string{"CC-BY-4.0", "CC0-1.0"}

func contributedLicense(license string) error {
	license = strings.TrimSpace(license)
	if slices.Contains(contributedLicenses, license) {
		return nil
	}
	if strings.EqualFold(license, "private") {
		return fmt.Errorf("check public redistribution and specify %s", strings.Join(contributedLicenses, " or "))
	}
	return fmt.Errorf("license %q is not accepted for contributed fields, use %s", license, strings.Join(contributedLicenses, " or "))
}
