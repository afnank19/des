package main

import "fmt"

func main() {

	var plaintext string = "ABCDEFGH"
	var key string = "nrhaltrz"

	pTBytes := []byte(plaintext)
	keyBytes := []byte(key)

	fmt.Println("KEY BYTES", keyBytes)
	Encrypt64([8]byte(pTBytes), [8]byte(keyBytes))
}

// 64-bit plain text, and 64-bit key
func Encrypt64(plainText [8]byte, key [8]byte) {
	GenerateRoundKeys(key)
	getReducedKey(key) // validation
	// fmt.Println(plainText)
	// fmt.Printf("%08b\n", plainText[0])
	// fmt.Println(key)

	data := InitialPermutation(plainText)
	fmt.Println("DATA", data)
}

// 64-bit plaintext in
// 64-bit output
func InitialPermutation(plainText [8]byte) [8]byte {
	var permutatedBits [64]uint8

	var plainTextBits [64]uint8

	bitIndex := 0
	for i := range 8 { // for each byte
		for j := 7; j >= 0; j-- { // for each bit in the byte
			plainTextBits[bitIndex] = (plainText[i] >> j) & 1
			bitIndex++
		}
	}

	fmt.Println("PLAIN TEXT BITS:", plainTextBits)

	for i, val := range INITIAL_PERMUTATION {
		permutatedBits[i] = plainTextBits[val-1]
	}

	fmt.Println("POST PERMUTATION BITS:", permutatedBits)

	permuted := bitsToBytes(permutatedBits)

	fmt.Println("POST PERMUTATION BYTES:", permuted)

	return permuted
}
