package main

import "fmt"

var KEY_ROTATION = [16]uint8{1, 1, 2, 2, 2, 2, 2, 2, 1, 2, 2, 2, 2, 2, 2, 1}

func GenerateRoundKeys(key [8]byte) [][48]uint8 {
	var roundKeys [][48]uint8

	keyBits64 := BytesToBits(key) // these are 64 bits

	var keyPC1 [56]uint8

	// KEY_PC_1 slice has already skipped indexes 8,16 etc
	fmt.Println("* APPLYING PC-1 to KEY")
	for i, val := range KEY_PERMUTATION_CHOICE_1 {
		keyPC1[i] = keyBits64[val-1]
	}

	// fmt.Println(" * 56-bit PC1 key:", keyPC1)
	PrettyPrintBits(keyPC1[:], 7, " * 56-bit PC1 key:", true)

	// Initially splitting the key
	left28 := keyPC1[:28]
	right28 := keyPC1[28:]

	// 16 rounds of key gen
	for i := 0; i < 16; i++ {
		fmt.Println("* KEY SCHEDULE FOR ROUND ", i+1)

		PrettyPrintBits(left28, 7, " * LEFT 28-bits:", true)
		PrettyPrintBits(right28, 7, " * RIGHT 28-bits:", true)

		left28 = getRotatedKey(left28, int(KEY_ROTATION[i]))
		right28 = getRotatedKey(right28, int(KEY_ROTATION[i]))

		var combinedRotatedKey []uint8
		combinedRotatedKey = append(combinedRotatedKey, left28...)
		combinedRotatedKey = append(combinedRotatedKey, right28...)

		// fmt.Println("COMBINED L AND R KEY:", combinedRotatedKey)
		PrettyPrintBits(combinedRotatedKey, 7, " * COMBINED L and R key:", true)
		// this is the round key, to be used in the round
		var keyPC2 [48]uint8

		fmt.Println("* APPLYING PC-2 to ROUND KEY")
		for i, val := range KEY_PERMUTATION_CHOICE_2 {
			keyPC2[i] = combinedRotatedKey[val-1]
		}

		// fmt.Println("48-bit PC2 key (ROUND KEY):", keyPC2)
		PrettyPrintBits(keyPC2[:], 8, " * 48-bit PC2 key (ROUND KEY):", true)
		roundKeys = append(roundKeys, keyPC2)
		fmt.Println("[-] END ROUND ", i+1)
		fmt.Println()
	}

	return roundKeys
}

// This func is for reference
func getReducedKey(key [8]byte) [7]byte {
	reduced := [7]byte{}
	var temp byte = 0
	for ind, val := range KEY_PERMUTATION_CHOICE_1 {
		temp = (temp << 1) | ((key[val/8] >> (8 - val%8)) & 1)
		reduced[ind/8] = temp
	}
	fmt.Println("Validation PC1:", reduced)
	return reduced
}

// handles the different amount of rotation needed for different rounds
func getRotatedKey(key28 []uint8, rotationAmount int) []uint8 {
	for range rotationAmount {
		key28 = rotateKeyLeft(key28)
	}

	return key28
}

// Rotates key by 1 bit
func rotateKeyLeft(key28 []uint8) []uint8 {
	firstBit := key28[0]

	for i := range len(key28) - 1 {
		key28[i] = key28[i+1]
	}

	key28[len(key28)-1] = firstBit

	// fmt.Println("ROTATED BY 1", key28)
	return key28
}
