package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/toxyl/flo"
)

func Test_Scanner(t *testing.T) {
	start, end, blockSize := 0x0000, 0x1FFFF, 100
	testBlocks := [][2]rune{}
	for i := start; i < end; i += blockSize {
		testBlocks = append(testBlocks, [2]rune{rune(i), rune(i + (blockSize - 1))})
	}
	for i, block := range testBlocks {
		id := fmt.Sprint(i)
		fmt.Printf("Processing %d\n", i)
		sb := strings.Builder{}
		sb.WriteString("package main\n\n")
		sb.WriteString("var carriersTested" + id + " = map[rune]string{\n")
		n := 0
		for r := block[0]; r <= block[1]; r++ {
			if slices.Contains(carriersGood, r) || slices.Contains(carriersBad, r) {
				continue
			}
			sb.WriteString(fmt.Sprintf("\t0x%04X: \"%s\",\n", r, encode("Hello there", string(r))))
			n++
		}
		if n > 0 {
			sb.WriteString("}\n\n")
			filename := fmt.Sprintf("data/0x%05X/main_test.go", block[0])
			if err := flo.File(filename).StoreString(sb.String()); err != nil {
				fmt.Printf("Error creating file %s: %v\n", filename, err)
				return
			}
		}
	}
}

func Test_Roundtrip(t *testing.T) {
	start, end, blockSize := 0x0000, 0x1FFFF, 1000
	testBlocks := [][2]rune{}
	for i := start; i < end; i += blockSize {
		testBlocks = append(testBlocks, [2]rune{rune(i), rune(i + (blockSize - 1))})
	}
	for i, block := range testBlocks {
		fmt.Printf("Processing %d\n", i)
		sb := strings.Builder{}
		sb.WriteString("package main\n\n")
		sb.WriteString("var carrierNotWorking = map[rune]string{\n")
		n := 0
		for r := block[0]; r <= block[1]; r++ {
			input := "Hello there"
			encoded := encode(input, string(r))
			decoded := decode(encoded)
			if decoded != input {
				sb.WriteString(fmt.Sprintf("\t0x%04X: // failed\n", r))
				n++
			}
		}
		if n > 0 {
			sb.WriteString("}\n\n")
			filename := fmt.Sprintf("data/0x%05X/main_test.go", block[0])
			if err := flo.File(filename).StoreString(sb.String()); err != nil {
				fmt.Printf("Error creating file %s: %v\n", filename, err)
				return
			}
		}
	}
}
