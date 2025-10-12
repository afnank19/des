package main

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
