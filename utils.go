package main

import "fmt"

func bitsToBytes(bits [64]uint8) [8]byte {
	var bytes [8]byte
	for i := 0; i < 8; i++ {
		var b byte = 0
		for j := 0; j < 8; j++ {
			b = (b << 1) | bits[i*8+j]
		}
		bytes[i] = b
	}
	return bytes
}

func BytesToBits(bytes [8]byte) [64]uint8 {
	var bits [64]uint8

	bitIndex := 0
	for i := range 8 { // for each byte
		for j := 7; j >= 0; j-- { // for each bit in the byte
			bits[bitIndex] = (bytes[i] >> j) & 1
			bitIndex++
		}
	}

	return bits
}

// func PrettyPrintBits(bits []uint8, groupSize int, prefixStr string) {
// 	fmt.Print(prefixStr+"\n", "  [")
// 	if groupSize <= 0 {
// 		groupSize = len(bits) // default: print all on one line
// 	}

// 	for i, b := range bits {
// 		fmt.Printf("%d", b)
// 		if i == len(bits)-1 {
// 			fmt.Print("")
// 			continue
// 		}

// 		if (i+1)%groupSize == 0 {
// 			fmt.Print("\n   ") // new line every groupSize bits
// 		}
// 	}

// 	// Handle case where bits don’t divide evenly
// 	if len(bits)%groupSize != 0 {
// 		fmt.Println()
// 	}
// 	fmt.Print("]\n")
// }

func PrettyPrintBits(bits []uint8, groupSize int, prefixStr string, oneLine bool) {
	fmt.Print(prefixStr + "  [")

	if groupSize <= 0 {
		groupSize = len(bits) // default: print all on one line
	}

	for i, b := range bits {
		fmt.Printf("%d", b)

		// If it's not the last bit, decide what separator to use
		if i < len(bits)-1 {
			if (i+1)%groupSize == 0 {
				if oneLine {
					fmt.Print(" ") // space between groups on one line
				} else {
					fmt.Print("\n   ") // newline and indent for multi-line mode
				}
			}
		}
	}

	// Finish with closing bracket
	fmt.Print("]\n")
}
