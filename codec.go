package main

import (
	"strings"
)

// Unicode variation selectors for encoding
const (
	VS1  = "\uFE00"
	VS2  = "\uFE01"
	VS3  = "\uFE02"
	VS4  = "\uFE03"
	VS5  = "\uFE04"
	VS6  = "\uFE05"
	VS7  = "\uFE06"
	VS8  = "\uFE07"
	VS9  = "\uFE08"
	VS10 = "\uFE09"
	VS11 = "\uFE0A"
	VS12 = "\uFE0B"
	VS13 = "\uFE0C"
	VS14 = "\uFE0D"
	VS15 = "\uFE0E"
	VS16 = "\uFE0F"
)

func byteToHex(b byte) []int {
	return []int{int(b >> 4), int(b & 0x0F)}
}

func encode(input, char string) string {
	var result strings.Builder

	for _, b := range []byte(input) {
		// Convert byte to base-16 representation (2 hex digits)
		hex := byteToHex(b)

		// Convert each hex digit to variation selector
		for _, digit := range hex {
			switch digit {
			case 0:
				result.WriteString(VS1)
			case 1:
				result.WriteString(VS2)
			case 2:
				result.WriteString(VS3)
			case 3:
				result.WriteString(VS4)
			case 4:
				result.WriteString(VS5)
			case 5:
				result.WriteString(VS6)
			case 6:
				result.WriteString(VS7)
			case 7:
				result.WriteString(VS8)
			case 8:
				result.WriteString(VS9)
			case 9:
				result.WriteString(VS10)
			case 10:
				result.WriteString(VS11)
			case 11:
				result.WriteString(VS12)
			case 12:
				result.WriteString(VS13)
			case 13:
				result.WriteString(VS14)
			case 14:
				result.WriteString(VS15)
			case 15:
				result.WriteString(VS16)
			}
		}
	}

	return char + result.String()
}

func decode(input string) string {
	var out []rune
	var nibbles []int
	inHidden := false

	flush := func() {
		if len(nibbles) < 2 {
			nibbles = nibbles[:0]
			return
		}
		buf := make([]byte, 0, len(nibbles)/2)
		for i := 0; i+1 < len(nibbles); i += 2 {
			b := byte((nibbles[i] << 4) | nibbles[i+1])
			buf = append(buf, b)
		}
		out = append(out, []rune(string(buf))...)
		nibbles = nibbles[:0]
	}

	for _, r := range input {
		if r >= 0xFE00 && r <= 0xFE0F {
			if !inHidden {
				// Drop the carrier rune just before the first selector
				if len(out) > 0 {
					out = out[:len(out)-1]
				}
				inHidden = true
			}
			nibbles = append(nibbles, int(r-0xFE00))
			continue
		}
		if inHidden {
			flush()
			inHidden = false
		}
		out = append(out, r)
	}
	if inHidden {
		flush()
	}
	return string(out)
}
