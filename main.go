package main

import (
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/toxyl/flo"
)

func generate(template, payload, carrier string) string {
	return strings.ReplaceAll(template, "{{PAYLOAD}}", encode(payload, carrier))
}

func parseCarrier(input string) (string, error) {
	if input == "" {
		return string(carriersGood[rand.IntN(len(carriersGood)-1)]), nil
	}
	if strings.HasPrefix(strings.ToLower(input), "0x") {
		hexStr := input[2:]
		if len(hexStr) == 0 {
			return "", fmt.Errorf("empty hex code")
		}
		codePoint, err := strconv.ParseInt(hexStr, 16, 32)
		if err != nil {
			return "", fmt.Errorf("invalid hex code '%s': %w", input, err)
		}
		r := rune(codePoint)
		carrier := string(r)
		if slices.Contains(carriersBad, r) {
			return "", fmt.Errorf("carrier '%s' is not well suited for the task", string(r))
		}
		return carrier, nil
	}
	return input, nil
}

func main() {
	var templateFile = flag.String("template", "", "Template to use (path to file)")
	var payloadFile = flag.String("payload", "", "Payload to use (path to file)")
	var outputFile = flag.String("output", "", "Output file")
	var carrier = flag.String("carrier", "", "Carrier to use (can be a character or hex code like 0x00BA; uses a random carrier by default)")
	var encodedFile = flag.String("encoded", "", "Input file with hidden payload to decode")
	flag.Parse()

	// Decode mode when -encoded and -output are provided
	if *encodedFile != "" {
		if *outputFile == "" {
			flag.Usage()
			return
		}
		if err := flo.File(*outputFile).StoreString(
			decode(
				flo.File(*encodedFile).AsString(),
			),
		); err != nil {
			fmt.Fprintf(os.Stderr, "Error writing output file: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if *templateFile == "" || *outputFile == "" || *payloadFile == "" {
		flag.Usage()
		return
	}

	parsedChar, err := parseCarrier(*carrier)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing character: %v\n", err)
		os.Exit(1)
	}

	if err := flo.File(*outputFile).StoreString(
		generate(
			flo.File(*templateFile).AsString(),
			flo.File(*payloadFile).AsString(),
			parsedChar,
		)); err != nil {
		fmt.Fprintf(os.Stderr, "Error writing output file: %v\n", err)
		os.Exit(1)
	}
}
