// Package truncate provides utilities for bit manipulation and truncation operations.
package truncate

// MSB keeps the Most Significant Bits, truncating from the right (end).
func MSB(data []byte, precision int) []byte {
	if len(data) == 0 {
		return []byte{}
	}

	totalBits := len(data) * 8

	// If precision >= total bits, return a copy unchanged
	if precision >= totalBits {
		result := make([]byte, len(data))
		copy(result, data)
		return result
	}

	// If precision <= 0, return empty slice
	if precision <= 0 {
		return []byte{}
	}

	// Calculate the minimum number of bytes needed
	// e.g., 10 bits needs 2 bytes, 16 bits needs 2 bytes, 17 bits needs 3 bytes
	bytesNeeded := (precision + 7) / 8

	result := make([]byte, bytesNeeded)

	// Calculate how many full bytes to copy
	fullBytes := precision / 8
	remainingBits := precision % 8

	// Copy full bytes
	if fullBytes > 0 {
		copy(result[:fullBytes], data[:fullBytes])
	}

	// Handle partial byte if there are remaining bits
	if remainingBits > 0 {
		// Create mask to keep only the top 'remainingBits' bits
		// e.g., remainingBits=6 -> mask=0b11111100 (0xFC)
		mask := byte(0xFF << (8 - remainingBits))
		result[fullBytes] = data[fullBytes] & mask
	}

	return result
}
