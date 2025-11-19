// cibp-gen - Code generator for CIBP schemas
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/SivaprasadTamatam/cibp/internal/codegen"
	"github.com/SivaprasadTamatam/cibp/internal/parser"
)

const version = "1.0.0"

func main() {
	var (
		showVersion = flag.Bool("version", false, "Show version")
		input       = flag.String("input", "", "Input .cibp schema file")
		output      = flag.String("output", "", "Output directory")
		lang        = flag.String("lang", "go", "Target language (go, c, python, rust)")
		pkg         = flag.String("package", "", "Package name (for Go)")
		verbose     = flag.Bool("v", false, "Verbose output")
	)
	flag.Parse()

	if *showVersion {
		fmt.Printf("cibp-gen version %s\n", version)
		return
	}

	if *input == "" {
		printUsage()
		os.Exit(1)
	}

	if *output == "" {
		*output = filepath.Dir(*input)
	}

	if *verbose {
		fmt.Printf("🔧 CIBP Code Generator v%s\n", version)
		fmt.Printf("Input: %s\n", *input)
		fmt.Printf("Output: %s\n", *output)
		fmt.Printf("Language: %s\n", *lang)
		if *pkg != "" {
			fmt.Printf("Package: %s\n", *pkg)
		}
		fmt.Println()
	}

	// Parse schema file
	if *verbose {
		fmt.Printf("📖 Parsing schema file...\n")
	}

	schema, err := parser.ParseSchemaFile(*input)
	if err != nil {
		log.Fatalf("Failed to parse schema: %v", err)
	}

	if *verbose {
		fmt.Printf("✅ Parsed schema: %s v%s\n", schema.Name, schema.Version)
		fmt.Printf("   Namespace: %s\n", schema.Namespace)
		fmt.Printf("   Structs: %d\n", len(schema.Structs))
		fmt.Printf("   Enums: %d\n", len(schema.Enums))
		fmt.Println()
	}

	// Generate code
	if *verbose {
		fmt.Printf("⚙️  Generating %s code...\n", *lang)
	}

	var generator codegen.Generator
	switch *lang {
	case "go":
		generator = codegen.NewGoGenerator()
		if *pkg != "" {
			generator.SetOption("package", *pkg)
		}
	case "c":
		generator = codegen.NewCGenerator()
	case "python":
		generator = codegen.NewPythonGenerator()
	case "rust":
		generator = codegen.NewRustGenerator()
	default:
		log.Fatalf("Unsupported language: %s", *lang)
	}

	files, err := generator.Generate(schema)
	if err != nil {
		log.Fatalf("Failed to generate code: %v", err)
	}

	// Write output files
	for _, file := range files {
		outputPath := filepath.Join(*output, file.Name)

		if *verbose {
			fmt.Printf("📝 Writing %s (%d bytes)\n", outputPath, len(file.Content))
		}

		// Create output directory if it doesn't exist
		outputDir := filepath.Dir(outputPath)
		if err := os.MkdirAll(outputDir, 0755); err != nil {
			log.Fatalf("Failed to create output directory: %v", err)
		}

		err := os.WriteFile(outputPath, file.Content, 0644)
		if err != nil {
			log.Fatalf("Failed to write file %s: %v", outputPath, err)
		}
	}

	if *verbose {
		fmt.Printf("\n✅ Generated %d files successfully!\n", len(files))
	} else {
		fmt.Printf("Generated %d files in %s\n", len(files), *output)
	}
}

func printUsage() {
	fmt.Printf("cibp-gen - CIBP Code Generator v%s\n\n", version)
	fmt.Println("USAGE:")
	fmt.Println("  cibp-gen -input SCHEMA [OPTIONS]")
	fmt.Println("")
	fmt.Println("OPTIONS:")
	fmt.Println("  -input FILE       Input .cibp schema file (required)")
	fmt.Println("  -output DIR       Output directory (default: same as input)")
	fmt.Println("  -lang LANGUAGE    Target language: go, c, python, rust (default: go)")
	fmt.Println("  -package NAME     Package name for Go (default: from schema)")
	fmt.Println("  -v                Verbose output")
	fmt.Println("  -version          Show version")
	fmt.Println("")
	fmt.Println("EXAMPLES:")
	fmt.Println("  cibp-gen -input user.cibp -lang go")
	fmt.Println("  cibp-gen -input user.cibp -output ./gen -lang c")
	fmt.Println("  cibp-gen -input user.cibp -lang python -package myapi")
}
