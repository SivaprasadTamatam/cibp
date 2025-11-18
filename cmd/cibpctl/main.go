// cibpctl - CLI tool for CIBP operations
package main

import (
	"flag"
	"fmt"
	"io/ioutil"
	"log"
	"os"

	"github.com/SivaprasadTamatam/cibp/pkg/cibp"
)

const version = "1.0.0"

func main() {
	var (
		showVersion = flag.Bool("version", false, "Show version")
		inspect     = flag.String("inspect", "", "Inspect CIBP file")
		validate    = flag.String("validate", "", "Validate CIBP file")
		hexDump     = flag.Bool("hex", false, "Show hex dump")
		verbose     = flag.Bool("v", false, "Verbose output")
	)
	flag.Parse()

	if *showVersion {
		fmt.Printf("cibpctl version %s\n", version)
		return
	}

	if *inspect != "" {
		inspectFile(*inspect, *hexDump, *verbose)
		return
	}

	if *validate != "" {
		validateFile(*validate, *verbose)
		return
	}

	printUsage()
}

func inspectFile(filename string, showHex, verbose bool) {
	data, err := ioutil.ReadFile(filename)
	if err != nil {
		log.Fatalf("Failed to read file: %v", err)
	}

	fmt.Printf("📁 File: %s\n", filename)
	fmt.Printf("📏 Size: %d bytes\n\n", len(data))

	// Get message info
	info, err := cibp.GetMessageInfo(data)
	if err != nil {
		log.Fatalf("Failed to get message info: %v", err)
	}

	fmt.Printf("📊 Message Information:\n")
	fmt.Printf("  Schema ID: %d\n", info.SchemaID)
	fmt.Printf("  Version: %d\n", info.Version)
	fmt.Printf("  Field Count: %d\n", info.FieldCount)
	fmt.Printf("  Data Length: %d bytes\n", info.DataLength)
	fmt.Printf("  Flags: 0x%02x\n", info.Flags)
	if info.HasSchema {
		fmt.Printf("  Schema Version: %s\n", info.SchemaVersion)
		fmt.Printf("  Schema Namespace: %s\n", info.SchemaNamespace)
	}

	// Parse header
	header, err := cibp.DecodeHeader(data)
	if err != nil {
		log.Fatalf("Failed to decode header: %v", err)
	}

	fmt.Printf("\n🔧 Wire Format Breakdown:\n")
	fmt.Printf("  Header: %d bytes\n", cibp.HeaderSize)
	fmt.Printf("  Offset Table: %d bytes (%d fields × %d bytes)\n",
		int(header.FieldCount)*cibp.OffsetSize, header.FieldCount, cibp.OffsetSize)
	fmt.Printf("  Data Section: %d bytes\n", header.DataLength)

	if verbose {
		fmt.Printf("\n📋 Header Details:\n")
		fmt.Printf("  Magic: %s\n", string(header.Magic[:]))
		fmt.Printf("  Version: %d\n", header.Version)
		fmt.Printf("  Flags: 0x%02x\n", header.Flags)
		fmt.Printf("  Schema ID: %d\n", header.SchemaID)
		fmt.Printf("  Field Count: %d\n", header.FieldCount)
		fmt.Printf("  Data Length: %d\n", header.DataLength)
		fmt.Printf("  Reserved: %d\n", header.Reserved)
	}

	if showHex {
		fmt.Printf("\n🔢 Hex Dump:\n")
		printHexDump(data)
	}
}

func validateFile(filename string, verbose bool) {
	data, err := ioutil.ReadFile(filename)
	if err != nil {
		log.Fatalf("Failed to read file: %v", err)
	}

	fmt.Printf("🔍 Validating: %s\n", filename)

	err = cibp.ValidateMessage(data)
	if err != nil {
		fmt.Printf("❌ Validation FAILED: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✅ Validation PASSED\n")

	if verbose {
		info, _ := cibp.GetMessageInfo(data)
		fmt.Printf("📊 Message is valid CIBP format:\n")
		fmt.Printf("  Schema ID: %d\n", info.SchemaID)
		fmt.Printf("  Fields: %d\n", info.FieldCount)
		fmt.Printf("  Size: %d bytes\n", info.MessageSize)
	}
}

func printHexDump(data []byte) {
	const bytesPerLine = 16

	for i := 0; i < len(data); i += bytesPerLine {
		end := i + bytesPerLine
		if end > len(data) {
			end = len(data)
		}

		// Print offset
		fmt.Printf("%08x  ", i)

		// Print hex bytes
		for j := i; j < end; j++ {
			fmt.Printf("%02x ", data[j])
		}

		// Pad if partial line
		for j := end; j < i+bytesPerLine; j++ {
			fmt.Printf("   ")
		}

		// Print ASCII representation
		fmt.Printf(" |")
		for j := i; j < end; j++ {
			if data[j] >= 32 && data[j] <= 126 {
				fmt.Printf("%c", data[j])
			} else {
				fmt.Printf(".")
			}
		}
		fmt.Printf("|\n")
	}
}

func printUsage() {
	fmt.Printf("cibpctl - CIBP CLI Tool v%s\n\n", version)
	fmt.Println("USAGE:")
	fmt.Println("  cibpctl [OPTIONS]")
	fmt.Println("")
	fmt.Println("OPTIONS:")
	fmt.Println("  -inspect FILE     Inspect CIBP message file")
	fmt.Println("  -validate FILE    Validate CIBP message file")
	fmt.Println("  -hex              Show hex dump (with -inspect)")
	fmt.Println("  -v                Verbose output")
	fmt.Println("  -version          Show version")
	fmt.Println("")
	fmt.Println("EXAMPLES:")
	fmt.Println("  cibpctl -inspect message.cibp")
	fmt.Println("  cibpctl -inspect message.cibp -hex -v")
	fmt.Println("  cibpctl -validate message.cibp")
}
