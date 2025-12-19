// Locus represents a spatial decomposition engine using arbitrary precision arithmetic.
//
// This implementation uses *big.Int throughout for theoretically unlimited precision.
// For maximum performance scenarios with fixed precision, see pkg/locus-max.
//
// Coordinate System Convention:
// - All coordinates and indices are zero-based (starting from 0)
// - Origin is positioned at the bottom-left-front corner
// - In global representation, axes are projected in the first octant:
//   - X-axis: grows to the right (positive direction)
//   - Y-axis: grows upward (positive direction)
//   - Z-axis: grows inward, away from the observer (positive direction)
//
// Version: 0.1.0
// Author: Danthur Lice
package locus

import (
	"math/big"
)

// Locus defines a 3D hierarchical spatial structure with arbitrary precision.
type Locus struct {
	DimensionX *big.Int
	DimensionY *big.Int
	DimensionZ *big.Int
	Levels     *big.Int
}

// XYZ represents global coordinates in arbitrary precision.
type XYZ struct {
	X *big.Int
	Y *big.Int
	Z *big.Int
}

// Helper constants
var (
	zero = big.NewInt(0)
	one  = big.NewInt(1)
)

// New creates a new Locus instance with the given dimensions and levels.
func New(dimX, dimY, dimZ, levels *big.Int) *Locus {
	return &Locus{
		DimensionX: new(big.Int).Set(dimX),
		DimensionY: new(big.Int).Set(dimY),
		DimensionZ: new(big.Int).Set(dimZ),
		Levels:     new(big.Int).Set(levels),
	}
}

// NewFromInt64 is a convenience constructor that accepts int64 values.
func NewFromInt64(dimX, dimY, dimZ, levels int64) *Locus {
	return &Locus{
		DimensionX: big.NewInt(dimX),
		DimensionY: big.NewInt(dimY),
		DimensionZ: big.NewInt(dimZ),
		Levels:     big.NewInt(levels),
	}
}

// CellsPerLevel returns the number of cells per level (DimX * DimY * DimZ).
func (l *Locus) CellsPerLevel() *big.Int {
	result := new(big.Int)
	result.Mul(l.DimensionX, l.DimensionY)
	result.Mul(result, l.DimensionZ)
	return result
}

// BitsPerLevel returns how many bits are needed to encode a SINGLE level.
func (l *Locus) BitsPerLevel() int {
	cells := l.CellsPerLevel()
	if cells.Cmp(one) <= 0 {
		return 0
	}
	// BitLen(cells-1) gives the number of bits needed to represent 0 to cells-1
	cellsMinusOne := new(big.Int).Sub(cells, one)
	return cellsMinusOne.BitLen()
}

// Precision returns the total precision in bits.
func (l *Locus) Precision() *big.Int {
	bitsPerLevel := big.NewInt(int64(l.BitsPerLevel()))
	return new(big.Int).Mul(bitsPerLevel, l.Levels)
}

// TotalCells returns the total number of addressable cells (CellsPerLevel^Levels).
func (l *Locus) TotalCells() *big.Int {
	result := big.NewInt(1)
	cells := l.CellsPerLevel()

	i := big.NewInt(0)
	for i.Cmp(l.Levels) < 0 {
		result.Mul(result, cells)
		i.Add(i, one)
	}
	return result
}

// BytesToVector converts a byte slice (hash) into a coordinate vector path.
func (l *Locus) BytesToVector(data []byte) []*big.Int {
	if l.Levels.Cmp(zero) <= 0 {
		return []*big.Int{}
	}

	bitsPerLevel := l.BitsPerLevel()
	maxLevels := l.Levels.Int64() // Safe for practical use

	// Direct byte mapping for 8-bit case
	if bitsPerLevel == 8 {
		count := int64(len(data))
		if count > maxLevels {
			count = maxLevels
		}
		result := make([]*big.Int, count)
		for i := int64(0); i < count; i++ {
			result[i] = big.NewInt(int64(data[i]))
		}
		return result
	}

	// General bit reading
	totalBits := len(data) * 8
	maxCount := totalBits / bitsPerLevel
	if int64(maxCount) > maxLevels {
		maxCount = int(maxLevels)
	}

	result := make([]*big.Int, 0, maxCount)
	currentBitOffset := 0

	for i := 0; i < maxCount; i++ {
		if currentBitOffset+bitsPerLevel > totalBits {
			break
		}
		val := readBits(data, currentBitOffset, bitsPerLevel)
		result = append(result, new(big.Int).SetUint64(val))
		currentBitOffset += bitsPerLevel
	}

	return result
}

// VectorToBytes reconstructs the byte array from a coordinate vector.
func (l *Locus) VectorToBytes(vector []*big.Int) []byte {
	if len(vector) == 0 {
		return []byte{}
	}

	bitsPerLevel := l.BitsPerLevel()
	totalBits := len(vector) * bitsPerLevel
	bytesNeeded := (totalBits + 7) / 8
	result := make([]byte, bytesNeeded)

	currentBitOffset := 0
	for _, idx := range vector {
		writeBits(result, currentBitOffset, idx.Uint64(), bitsPerLevel)
		currentBitOffset += bitsPerLevel
	}

	return result
}

// VectorToCell converts a hierarchical vector path to a linear absolute cell index.
// Performs polynomial expansion: v[0]*C^(n-1) + ... + v[n]
func (l *Locus) VectorToCell(vector []*big.Int) *big.Int {
	total := big.NewInt(0)
	cells := l.CellsPerLevel()

	for _, idx := range vector {
		total.Mul(total, cells)
		total.Add(total, idx)
	}

	// Pad with zeros for missing levels
	vectorLen := big.NewInt(int64(len(vector)))
	remaining := new(big.Int).Sub(l.Levels, vectorLen)

	i := big.NewInt(0)
	for i.Cmp(remaining) < 0 {
		total.Mul(total, cells)
		i.Add(i, one)
	}

	return total
}

// CellToVector converts a linear absolute cell index back to a hierarchical vector path.
func (l *Locus) CellToVector(cell *big.Int) []*big.Int {
	if l.Levels.Cmp(zero) <= 0 {
		return []*big.Int{}
	}

	levels := int(l.Levels.Int64()) // Safe for practical use
	result := make([]*big.Int, levels)
	cells := l.CellsPerLevel()

	current := new(big.Int).Set(cell)
	remainder := new(big.Int)

	for i := levels - 1; i >= 0; i-- {
		current.DivMod(current, cells, remainder)
		result[i] = new(big.Int).Set(remainder)
	}

	// Trim trailing zeros
	cutoff := 0
	for i := levels - 1; i >= 0; i-- {
		if result[i].Cmp(zero) != 0 {
			cutoff = i + 1
			break
		}
	}

	return result[:cutoff]
}

// VectorToXYZ converts a hierarchical vector path to global X, Y, Z coordinates.
func (l *Locus) VectorToXYZ(vector []*big.Int) XYZ {
	coords := XYZ{
		X: big.NewInt(0),
		Y: big.NewInt(0),
		Z: big.NewInt(0),
	}

	localX := new(big.Int)
	localY := new(big.Int)
	localZ := new(big.Int)
	temp := new(big.Int)

	for _, idx := range vector {
		// Shift current coordinates up by one level
		coords.X.Mul(coords.X, l.DimensionX)
		coords.Y.Mul(coords.Y, l.DimensionY)
		coords.Z.Mul(coords.Z, l.DimensionZ)

		// Decode sector index into local x, y, z
		// idx = x * (DimY * DimZ) + y * DimZ + z
		temp.Set(idx)
		temp.DivMod(temp, l.DimensionZ, localZ)
		temp.DivMod(temp, l.DimensionY, localY)
		localX.Set(temp)

		// Add local coordinates
		coords.X.Add(coords.X, localX)
		coords.Y.Add(coords.Y, localY)
		coords.Z.Add(coords.Z, localZ)
	}

	// Pad for missing levels
	vectorLen := big.NewInt(int64(len(vector)))
	remaining := new(big.Int).Sub(l.Levels, vectorLen)

	i := big.NewInt(0)
	for i.Cmp(remaining) < 0 {
		coords.X.Mul(coords.X, l.DimensionX)
		coords.Y.Mul(coords.Y, l.DimensionY)
		coords.Z.Mul(coords.Z, l.DimensionZ)
		i.Add(i, one)
	}

	return coords
}

// XYZToVector converts global X, Y, Z coordinates back to a hierarchical vector path.
func (l *Locus) XYZToVector(coords XYZ) []*big.Int {
	if l.Levels.Cmp(zero) <= 0 {
		return []*big.Int{}
	}

	levels := int(l.Levels.Int64()) // Safe for practical use
	vector := make([]*big.Int, levels)

	currX := new(big.Int).Set(coords.X)
	currY := new(big.Int).Set(coords.Y)
	currZ := new(big.Int).Set(coords.Z)

	remX := new(big.Int)
	remY := new(big.Int)
	remZ := new(big.Int)

	strideYZ := new(big.Int).Mul(l.DimensionY, l.DimensionZ)

	for i := levels - 1; i >= 0; i-- {
		currX.DivMod(currX, l.DimensionX, remX)
		currY.DivMod(currY, l.DimensionY, remY)
		currZ.DivMod(currZ, l.DimensionZ, remZ)

		// idx = lx * strideYZ + ly * DimZ + lz
		idx := new(big.Int)
		idx.Mul(remX, strideYZ)
		temp := new(big.Int).Mul(remY, l.DimensionZ)
		idx.Add(idx, temp)
		idx.Add(idx, remZ)

		vector[i] = idx
	}

	// Trim trailing zeros
	cutoff := 0
	for i := levels - 1; i >= 0; i-- {
		if vector[i].Cmp(zero) != 0 {
			cutoff = i + 1
			break
		}
	}

	return vector[:cutoff]
}

// =========================================================================
// Private Helpers
// =========================================================================

func readBits(data []byte, offset int, count int) uint64 {
	if count == 0 {
		return 0
	}

	byteIdx := offset / 8
	if byteIdx >= len(data) {
		return 0
	}

	bitInByte := offset % 8

	if bitInByte == 0 && count == 8 {
		return uint64(data[byteIdx])
	}

	if count <= 8 && bitInByte+count <= 8 {
		shift := 8 - bitInByte - count
		mask := byte((1 << count) - 1)
		return uint64((data[byteIdx] >> shift) & mask)
	}

	var result uint64
	remaining := count
	currentPos := offset

	for remaining > 0 {
		byteIdx := currentPos / 8
		if byteIdx >= len(data) {
			result <<= remaining
			return result
		}

		bitInByte := currentPos % 8
		bitsAvailable := 8 - bitInByte

		toTake := bitsAvailable
		if toTake > remaining {
			toTake = remaining
		}

		val := data[byteIdx]
		shift := 8 - bitInByte - toTake
		mask := byte((1 << toTake) - 1)
		extracted := (val >> shift) & mask

		result = (result << toTake) | uint64(extracted)

		remaining -= toTake
		currentPos += toTake
	}

	return result
}

func writeBits(data []byte, offset int, val uint64, count int) {
	if count == 0 {
		return
	}

	remaining := count
	currentPos := offset

	for remaining > 0 {
		byteIdx := currentPos / 8
		if byteIdx >= len(data) {
			return
		}

		bitInByte := currentPos % 8
		bitsAvailable := 8 - bitInByte

		toTake := bitsAvailable
		if toTake > remaining {
			toTake = remaining
		}

		shiftSrc := remaining - toTake
		bitsToWrite := (val >> shiftSrc) & ((1 << toTake) - 1)

		shiftDst := 8 - bitInByte - toTake
		mask := byte(((1 << toTake) - 1) << shiftDst)

		data[byteIdx] = (data[byteIdx] & ^mask) | (byte(bitsToWrite) << shiftDst)

		remaining -= toTake
		currentPos += toTake
	}
}
