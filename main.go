package main

import (
	"encoding/base64"
	"encoding/hex"
	"fmt"
)

var bits48 = []uint8{
	1, 0, 1, 1, 0, 1,
	0, 1, 0, 0, 1, 1,
	1, 1, 0, 0, 0, 0,
	1, 0, 1, 0, 1, 1,
	0, 1, 1, 1, 0, 1,
	1, 0, 0, 1, 1, 0,
	0, 0, 1, 0, 0, 1,
	1, 1, 0, 1, 0, 0,
}

type Encrypt64Result struct {
	bits   [64]uint8
	bytes  [8]byte
	hex    string
	base64 string
}

func main() {

	var plaintext string = "ABCDEFGH"
	var key string = "abcdefgh"

	pTBytes := []byte(plaintext)
	keyBytes := []byte(key)

	fmt.Println("KEY BYTES", keyBytes)
	res := Encrypt64([8]byte(pTBytes), [8]byte(keyBytes))
	Decrypt64(res.bytes, [8]byte(keyBytes))
}

// 64-bit plain text, and 64-bit key
func Encrypt64(plainText [8]byte, key [8]byte) Encrypt64Result {
	subkeys := GenerateRoundKeys(key)
	// getReducedKey(key) // validation
	// fmt.Println(plainText)
	// fmt.Printf("%08b\n", plainText[0])
	// fmt.Println(key)

	data := InitialPermutation(plainText)
	fmt.Println("DATA", data)

	L0 := data[:32]
	R0 := data[32:]
	var L1 []uint8
	var R1 []uint8

	// 16 Rounds
	for i := 0; i < 16; i++ {
		L1 = R0

		// the F function
		ExpandedR0 := Expand([32]uint8(R0))
		R0_XOR := BitWiseXOR(ExpandedR0[:], subkeys[i][:])
		SBoxResult := PerformSBoxes([48]uint8(R0_XOR))
		PBoxResult := runPBox(SBoxResult)

		R1 = BitWiseXOR(PBoxResult[:], L0)
		L0 = L1
		R0 = R1
	}

	encrypted := R0
	encrypted = append(encrypted, L0...)
	fmt.Println("32 Bit swap: ", encrypted)

	finalEncryptedBits := FinalPermutation(encrypted)

	encryptedBytes := bitsToBytes(finalEncryptedBits)
	fmt.Println("Final Encrypted bits:", finalEncryptedBits)

	fmt.Println("Hex value: ", hex.EncodeToString(encryptedBytes[:]))
	fmt.Println("Base64 value: ", base64.StdEncoding.EncodeToString(encryptedBytes[:]))

	return Encrypt64Result{
		bits:   finalEncryptedBits,
		bytes:  encryptedBytes,
		hex:    hex.EncodeToString(encryptedBytes[:]),
		base64: base64.StdEncoding.EncodeToString(encryptedBytes[:]),
	}
}

func Decrypt64(cipherText [8]byte, key [8]byte) {
	subkeys := GenerateRoundKeys(key)

	data := InitialPermutation(cipherText)

	L0 := data[:32]
	R0 := data[32:]
	var L1 []uint8
	var R1 []uint8

	// Reverse order of the keys
	for i := 15; i >= 0; i-- {
		L1 = R0

		// the F function
		ExpandedR0 := Expand([32]uint8(R0))
		R0_XOR := BitWiseXOR(ExpandedR0[:], subkeys[i][:])
		SBoxResult := PerformSBoxes([48]uint8(R0_XOR))
		PBoxResult := runPBox(SBoxResult)

		R1 = BitWiseXOR(PBoxResult[:], L0)
		L0 = L1
		R0 = R1
	}

	decrypted := R0
	decrypted = append(decrypted, L0...)
	fmt.Println("32 Bit swap: ", decrypted)

	finalEncryptedBits := FinalPermutation(decrypted)

	encryptedBytes := bitsToBytes(finalEncryptedBits)
	fmt.Println("Final Decrypted bits:", finalEncryptedBits)

	fmt.Println("Hex value: ", hex.EncodeToString(encryptedBytes[:]))
	fmt.Println("Base64 value: ", base64.StdEncoding.EncodeToString(encryptedBytes[:]))
	fmt.Println("Decrypted text:", string(encryptedBytes[:]))
}

// 64-bit plaintext in
// 64-bit output
func InitialPermutation(plainText [8]byte) [64]uint8 {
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

	permuted := bitsToBytes(permutatedBits) // temp
	fmt.Println("POST PERMUTATION BYTES:", permuted)

	return permutatedBits
}

func FinalPermutation(in []uint8) (result [64]uint8) {
	for i, val := range FINAL_PERMUTATION {
		result[i] = in[val-1]
	}

	return result
}

// Expand 32 bits into 48 bits
func Expand(in [32]uint8) [48]uint8 {
	var output [48]uint8
	for i, val := range EXPANSION {
		output[i] = in[val-1]
	}

	return output
}

// Takes in the Expanded 48-bits from a round and XORs with the round key
func BitWiseXOR(a, b []uint8) []uint8 {
	var result []uint8
	for i := range a {
		result = append(result, a[i]^b[i])
	}

	return result
}

// Wrapper function to prepare bits for their respective S-Boxes
func PerformSBoxes(bits [48]uint8) []uint8 {
	splitBits := make([][]uint8, 8)
	for i := 0; i < 8; i++ {
		start := i * 6
		end := start + 6
		splitBits[i] = bits[start:end]
	}

	fmt.Println("8 Bits of 6:", splitBits)

	var result []uint8

	for i, val := range splitBits {
		bits4 := SBox(val, i)
		result = append(result, bits4...)
	}

	fmt.Println("POST S-Box 32-bits: ", result)
	return result
}

func SBox(bits6 []uint8, box int) (bits4 []uint8) {
	firstBit := bits6[0]
	lastBit := bits6[len(bits6)-1]

	// First and last bit to int for row
	row := (firstBit << 1) | lastBit

	// Middle 4 bits for column
	var column uint8 = 0
	for i := 1; i < 5; i++ {
		column = (column << 1) | bits6[i]
	}

	sBoxValue := S_BOXES[box][row][column]

	sBoxBits := make([]uint8, 4)
	for i := 0; i < 4; i++ {
		sBoxBits[3-i] = (sBoxValue >> i) & 1 // extract each bit, MSB first
	}
	// fmt.Println("ROW:", row)
	// fmt.Println("COLUMN:", column)

	// fmt.Println("USING S-BOX VALUE:", sBoxValue)
	// fmt.Println("S-Box Bits:", sBoxBits)

	return sBoxBits
}

// Run P-Box Permutation on 32-bit S-Box result
func runPBox(in []uint8) [32]uint8 {
	var result [32]uint8
	for i, val := range PERMUTATION {
		result[i] = in[val-1]
	}

	fmt.Println("POST P-Box:", result)
	return result
}
