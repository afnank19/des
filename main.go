package main

import (
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strconv"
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
	var plaintext string = "HAABAZAS"
	var key string = "nrhaltrz"

	pTBytes := []byte(plaintext)
	keyBytes := []byte(key)
	fmt.Println("KEY BYTES", keyBytes)

	fmt.Print("--BEGIN ENCRYPTION--\n\n")
	res := Encrypt64([8]byte(pTBytes), [8]byte(keyBytes))
	fmt.Print("--END ENCRYPTION--\n")

	fmt.Print("--BEGIN DECRYPTION--\n\n")
	Decrypt64(res.bytes, [8]byte(keyBytes))
	fmt.Print("--END DECRYPTION--\n")
}

// 64-bit plain text, and 64-bit key
func Encrypt64(plainText [8]byte, key [8]byte) Encrypt64Result {
	fmt.Println("* GENERATING ROUND KEYS")
	subkeys := GenerateRoundKeys(key)
	// getReducedKey(key) // validation
	// fmt.Println(plainText)
	// fmt.Printf("%08b\n", plainText[0])
	// fmt.Println(key)

	fmt.Println("* INITIAL PERMUTATION")
	data := InitialPermutation(plainText)
	fmt.Println("* IP COMPLETE")
	fmt.Println()

	L0 := data[:32]
	R0 := data[32:]
	var L1 []uint8
	var R1 []uint8

	// 16 Rounds
	for i := 0; i < 16; i++ {
		fmt.Println("* BEGIN ROUND", i+1)
		L1 = R0
		PrettyPrintBits(L0, 8, " * L"+strconv.Itoa(i), true)
		PrettyPrintBits(R0, 8, " * R"+strconv.Itoa(i), true)

		// the F function
		fmt.Println(" * Performing f-function")
		ExpandedR0 := Expand([32]uint8(R0))
		PrettyPrintBits(ExpandedR0[:], 6, " * Expanded 48-bits:", true)

		PrettyPrintBits(subkeys[i][:], 6, " * Round Key  (XOR):", true)
		R0_XOR := BitWiseXOR(ExpandedR0[:], subkeys[i][:])
		PrettyPrintBits(R0_XOR, 6, " * XOR Result:", true)

		SBoxResult := PerformSBoxes([48]uint8(R0_XOR))
		PrettyPrintBits(SBoxResult, 8, " * S-BOX Result:", true)

		PBoxResult := runPBox(SBoxResult)
		PrettyPrintBits(PBoxResult[:], 8, " * P-BOX Result:", true)

		R1 = BitWiseXOR(PBoxResult[:], L0)
		L0 = L1
		R0 = R1
		PrettyPrintBits(L0, 8, " * Post round - L"+strconv.Itoa(i+1), true)
		PrettyPrintBits(R0, 8, " * Post round - R"+strconv.Itoa(i+1), true)
		fmt.Println("[-] END ROUND")
	}
	fmt.Println()

	encrypted := R0
	encrypted = append(encrypted, L0...)
	PrettyPrintBits(encrypted, 8, "* Final 32-bit Swap:", true)

	finalEncryptedBits := FinalPermutation(encrypted)

	encryptedBytes := bitsToBytes(finalEncryptedBits)
	PrettyPrintBits(finalEncryptedBits[:], 8, "* Final Encrypted Bits:", true)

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
	fmt.Println("* GENERATING INVERSE ROUND KEYS")
	subkeys := GenerateRoundKeys(key)

	fmt.Println("* INITIAL PERMUTATION")
	data := InitialPermutation(cipherText)
	fmt.Println("* IP COMPLETE")
	fmt.Println()

	L0 := data[:32]
	R0 := data[32:]
	var L1 []uint8
	var R1 []uint8

	// Reverse order of the keys
	for i := 15; i >= 0; i-- {
		fmt.Println("* BEGIN ROUND", i+1)
		L1 = R0
		PrettyPrintBits(L0, 8, " * L"+strconv.Itoa(i), true)
		PrettyPrintBits(R0, 8, " * R"+strconv.Itoa(i), true)

		// the F function
		fmt.Println(" * Performing f-function")
		ExpandedR0 := Expand([32]uint8(R0))
		PrettyPrintBits(ExpandedR0[:], 6, " * Expanded 48-bits:", true)

		PrettyPrintBits(subkeys[i][:], 6, " * Round Key  (XOR):", true)
		R0_XOR := BitWiseXOR(ExpandedR0[:], subkeys[i][:])
		PrettyPrintBits(R0_XOR, 6, " * XOR Result:", true)

		SBoxResult := PerformSBoxes([48]uint8(R0_XOR))
		PrettyPrintBits(SBoxResult, 8, " * S-BOX Result:", true)

		PBoxResult := runPBox(SBoxResult)
		PrettyPrintBits(PBoxResult[:], 8, " * P-BOX Result:", true)

		R1 = BitWiseXOR(PBoxResult[:], L0)
		L0 = L1
		R0 = R1

		PrettyPrintBits(L0, 8, " * Post round - L"+strconv.Itoa(i+1), true)
		PrettyPrintBits(R0, 8, " * Post round - R"+strconv.Itoa(i+1), true)
		fmt.Println("[-] END ROUND")
		fmt.Println()
	}
	fmt.Println()

	decrypted := R0
	decrypted = append(decrypted, L0...)
	PrettyPrintBits(decrypted, 8, "* Final 32-bit Swap:", true)

	finalDecryptedBits := FinalPermutation(decrypted)

	encryptedBytes := bitsToBytes(finalDecryptedBits)
	PrettyPrintBits(finalDecryptedBits[:], 8, "* Final decrypted Bits:", true)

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

	PrettyPrintBits(plainTextBits[:], 8, " * Plain Text bits:", true)

	for i, val := range INITIAL_PERMUTATION {
		permutatedBits[i] = plainTextBits[val-1]
	}

	PrettyPrintBits(permutatedBits[:], 8, " * Post IP bits:", true)

	// permuted := bitsToBytes(permutatedBits) // temp
	// fmt.Println("POST PERMUTATION BYTES:", permuted)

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

	// fmt.Println("8 Bits of 6:", splitBits)

	var result []uint8

	for i, val := range splitBits {
		bits4 := SBox(val, i)
		result = append(result, bits4...)
	}

	// fmt.Println("POST S-Box 32-bits: ", result)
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

	// fmt.Println("POST P-Box:", result)
	return result
}
