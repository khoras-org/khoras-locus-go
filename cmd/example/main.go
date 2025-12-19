package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/big"

	"github.com/khoras-org/khoras-locus-go/pkg/locus"
	"github.com/khoras-org/khoras-locus-go/pkg/truncate"
)

func main() {
	// Create a real SHA-256 hash to use as input (32 bytes = 256 bits)
	hash := sha256.Sum256([]byte("khoras-test-input"))
	inputData := hash[:] // 32 bytes slice

	fmt.Println("=== Example SHA256 Input (32 bytes / 256 bits) ===")
	fmt.Printf("Input Hex: %x\n", inputData)
	fmt.Println("------------------------------------------------")

	// ---------------------------------------------------------
	// CASE 1: Small Locus (15 bits total precision)
	// ---------------------------------------------------------
	// Ex: 3 bits per level, 5 levels. Total 15 bits.
	lSmall := locus.NewFromInt64(2, 2, 2, 5)

	fmt.Printf("\n--- CASE 1: Small Locus (%s bits total) ---\n", lSmall.Precision())
	fmt.Printf("Config: %sx%sx%s (Levels: %s, Bits/Level: %d)\n",
		lSmall.DimensionX, lSmall.DimensionY, lSmall.DimensionZ, lSmall.Levels, lSmall.BitsPerLevel())

	vectorSmall := lSmall.BytesToVector(inputData)
	fmt.Printf("Vector Result: %v\n", vectorSmall)
	fmt.Println("(Note: Used only the first bits of the hash, the rest was ignored)")

	// Vector to bytes
	bytesSmall := lSmall.VectorToBytes(vectorSmall)

	precision := lSmall.Precision().Int64()
	MSB := truncate.MSB(inputData, int(precision))
	fmt.Printf("MSB Hex: %x\n", MSB)
	fmt.Printf("Bytes Result: %x\n", bytesSmall)

	// MSB == bytesSmall
	fmt.Printf("MSB == bytesSmall: %t\n", bytes.Equal(MSB, bytesSmall))

	// Vector to cell
	cellSmall := lSmall.VectorToCell(vectorSmall)
	fmt.Printf("Cell Result: %s\n", cellSmall)

	// Cell to vector
	vectorSmall2 := lSmall.CellToVector(cellSmall)
	fmt.Printf("Vector Result: %v\n", vectorSmall2)

	// Vector to xyz
	xyzSmall := lSmall.VectorToXYZ(vectorSmall)
	fmt.Printf("XYZ Result: X=%s Y=%s Z=%s\n", xyzSmall.X, xyzSmall.Y, xyzSmall.Z)

	// XYZ to vector
	vectorSmall3 := lSmall.XYZToVector(xyzSmall)
	fmt.Printf("Vector Result: %v\n", vectorSmall3)

	// ---------------------------------------------------------
	// CASE 2: Giant Locus (256 bits total precision)
	// ---------------------------------------------------------
	// We matched to the hash size (256 bits).
	// 8 bits/level * 32 levels = 256 bits.
	lHuge := locus.NewFromInt64(8, 8, 4, 32)

	fmt.Printf("\n--- CASE 2: Giant Locus (%s bits total) ---\n", lHuge.Precision())
	fmt.Printf("Config: %sx%sx%s (Levels: %s, Bits/Level: %d)\n",
		lHuge.DimensionX, lHuge.DimensionY, lHuge.DimensionZ, lHuge.Levels, lHuge.BitsPerLevel())

	vectorHuge := lHuge.BytesToVector(inputData)

	// Show vector (convert to readable format)
	fmt.Println("Vector Result:")
	printVector(vectorHuge)

	// Vector to bytes
	bytesHuge := lHuge.VectorToBytes(vectorHuge)
	fmt.Println("Bytes Result:")
	fmt.Printf("Input Hex:  %x\n", inputData)
	fmt.Printf("Output Hex: %x\n", bytesHuge)

	// Vector to cell
	cellHuge := lHuge.VectorToCell(vectorHuge)
	fmt.Printf("Cell Result: %s\n", cellHuge)

	// Cell to vector
	vectorHuge2 := lHuge.CellToVector(cellHuge)
	fmt.Println("Vector Result:")
	printVector(vectorHuge2)

	// Vector to xyz
	xyzHuge := lHuge.VectorToXYZ(vectorHuge)
	fmt.Printf("XYZ Result: X=%s Y=%s Z=%s\n", xyzHuge.X, xyzHuge.Y, xyzHuge.Z)

	// XYZ to vector
	vectorHuge3 := lHuge.XYZToVector(xyzHuge)
	fmt.Println("Vector Result:")
	printVector(vectorHuge3)
}

// printVector prints a []*big.Int vector in a readable format
func printVector(v []*big.Int) {
	vals := make([]string, len(v))
	for i, val := range v {
		vals[i] = val.String()
	}
	fmt.Printf("[")
	for i, s := range vals {
		if i > 0 {
			fmt.Printf(" ")
		}
		fmt.Printf("%s", s)
	}
	fmt.Printf("]\n")
}
