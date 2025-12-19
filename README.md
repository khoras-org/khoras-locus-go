# Khoras Locus

## Spatial Decomposition Engine

**Khoras Locus** is an arbitrary-precision spatial decomposition engine, serving as a core component of the **Khoras Protocol** or as a standalone indexer.

More than just a storage structure, Locus is a **deterministic navigation and mapping mechanism**. It acts as a spatial index inspired by hashing principles, mapping multiversal-scale coordinates into hierarchical identifiers and providing the mathematical "routes" to navigate vast coordinate systems.

With support for `*big.Int` throughout, Locus can address coordinate spaces that extend **beyond any physically meaningful scale**, limited only by available memory.

## The Vastness

Locus addresses spaces that transcend human comprehension:

| Magnitude   | Scale Comparison                                      |
| ----------- | ----------------------------------------------------- |
| $10^{3}$    | Friends & Family (Village Scale)                      |
| $10^{6}$    | Stadium Crowd (City Scale)                            |
| $10^{9}$    | Human Population (Planetary Scale)                    |
| $10^{11}$   | Stars in the Milky Way (Galactic Scale)               |
| $10^{14}$   | Cells in the Human Body (Biological Scale)            |
| $10^{19}$   | Grains of Sand on Earth (Geological Scale)            |
| $10^{24}$   | Stars in the Observable Universe (Cosmic Scale)       |
| $10^{31}$   | Bacteria on Earth (Biosphere Scale)                   |
| $10^{68}$   | Shuffling a Deck (52! permutations)                   |
| $10^{80}$   | Atoms in the Observable Universe (Universal Scale)    |
| $10^{100}$  | Googol Scale                                          |
| $10^{120}$  | Shannon Number (Chess Game Complexity)                |
| $10^{170}$  | Legal Positions in Go (WeiQi Complexity)              |
| $10^{∞}$    | **Khoras Locus** — Limited only by memory             |

Each configuration provides a deterministic mapping between identifiers and 3D coordinates, enabling applications from distributed databases to virtual universes.

## Mathematical Guarantee: O(1) Complexity

**Locus is mathematically O(1).** The algorithm performs a fixed number of operations regardless of the address space size, no iteration, no search, no traversal. Given an identifier, the coordinates are computed directly through arithmetic operations.

| Algorithm     | Complexity | To find 1 item in $10^{77}$ |
| ------------- | ---------- | --------------------------- |
| Linear Search | O(n)       | ~$10^{77}$ operations       |
| Binary Search | O(log n)   | ~256 operations             |
| Hash Table    | O(1) avg   | 1 operation                 |
| **Locus**     | **O(1)**   | **1 operation**             |

The time complexity is constant relative to the **number of addressable cells**. Whether the space contains 256 cells or $10^{10^{100}}$ cells, the number of operations remains the same.

### R&D Validation

Khoras Locus is an ongoing R&D project. A performance-optimized variant (`locus-max`) using custom arithmetic has validated the O(1) model empirically:

**BytesToVector only — equivalent to hash lookup**

| Bit Depth | Address Space           | Time          | Allocations |
| --------- | ----------------------- | ------------- | ----------- |
| 32 bits   | $2^{32}$ (4 billion)    | **~6 ns**     | 0           |
| 256 bits  | $2^{256}$ ($10^{77}$)   | **~14 ns**    | 0           |
| 512 bits  | $2^{512}$ ($10^{154}$)  | **~25 ns**    | 0           |

The time grows with **data width** (bytes processed), not with **address space size**. This confirms O(1) mathematical complexity.

## Features

- **Arbitrary Precision:** Uses `*big.Int` for unlimited coordinate spaces.
- **Customizable Topology:** Define arbitrary subdivision factors for X, Y, and Z axes.
- **Bi-directional Mapping:** Convert identifiers ↔ Coordinates ↔ Cell Indices.
- **Hierarchical Addressing:** Navigate from root to leaf via MSB-first encoding.
- **Deterministic & Stateless:** Same input always produces the same output.

## Installation

```bash
go get github.com/khoras-org/khoras-locus-go
```

## Quick Start

```go
package main

import (
    "crypto/sha256"
    "fmt"
    "github.com/khoras-org/khoras-locus-go/pkg/locus"
)

func main() {
    // Create a Locus with 8x8x4 sectors, 32 levels deep
    // Address space: (8*8*4)^32 ≈ 2^256 cells (perfect for SHA-256)
    l := locus.NewFromInt64(8, 8, 4, 32)
    
    // Hash some data
    hash := sha256.Sum256([]byte("Hello, Khoras!"))
    
    // Convert hash to hierarchical path (vector)
    vector := l.BytesToVector(hash[:])
    fmt.Printf("Path: %v\n", vector)
    
    // Convert path to absolute cell index
    cell := l.VectorToCell(vector)
    fmt.Printf("Cell: %s\n", cell)
    
    // Convert cell back to path (inverse operation)
    recoveredVector := l.CellToVector(cell)
    fmt.Printf("Recovered: %v\n", recoveredVector)
    
    // Convert path to 3D coordinates
    xyz := l.VectorToXYZ(vector)
    fmt.Printf("Coordinates: X=%s, Y=%s, Z=%s\n", xyz.X, xyz.Y, xyz.Z)
}
```

## API Reference

### Constructors

```go
// Create with *big.Int (unlimited precision)
l := locus.New(dimX, dimY, dimZ, levels *big.Int) *Locus

// Create with int64 (convenience)
l := locus.NewFromInt64(dimX, dimY, dimZ, levels int64) *Locus
```

### Core Operations

```go
// Hash → Hierarchical Path
vector := l.BytesToVector(data []byte) []*big.Int

// Path → Bytes
bytes := l.VectorToBytes(vector []*big.Int) []byte

// Path → Linear Cell Index
cell := l.VectorToCell(vector []*big.Int) *big.Int

// Cell Index → Path
vector := l.CellToVector(cell *big.Int) []*big.Int

// Path → 3D Coordinates
xyz := l.VectorToXYZ(vector []*big.Int) XYZ

// 3D Coordinates → Path
vector := l.XYZToVector(xyz XYZ) []*big.Int
```

### Configuration Queries

```go
l.CellsPerLevel() *big.Int  // DimX * DimY * DimZ
l.BitsPerLevel() int        // ceil(log2(CellsPerLevel))
l.Precision() *big.Int      // BitsPerLevel * Levels
l.TotalCells() *big.Int     // CellsPerLevel^Levels
```

## Architecture

### The Sector Concept

A **Sector** is the fundamental unit of subdivision.

$$
\text{SectorSize} = \text{Dim}_X \times \text{Dim}_Y \times \text{Dim}_Z
$$

### Bit Depth

$$
\text{Total Bits} = \text{Levels} \times \lceil \log_2(\text{SectorSize}) \rceil
$$

### Coordinate System Convention

- **Origin:** Bottom-Left-Front corner $(0, 0, 0)$
- **X-axis:** Grows to the Right
- **Y-axis:** Grows Upward
- **Z-axis:** Grows Inward (Depth)
- **Indexing:** Zero-based

## Truncation & Verification

Locus automatically **truncates** input bits that exceed the configured precision, processing from MSB (Most Significant Bit) to LSB.

```go
import "github.com/khoras-org/khoras-locus-go/pkg/truncate"

// Configure 256-bit Locus
l := locus.NewFromInt64(8, 8, 4, 32)
precision := int(l.Precision().Int64()) // 256

// Input: 512-bit SHA-512 hash
inputSHA512 := sha512.Sum512(data) 

// Store: Locus truncates to MSB 256 bits
vector := l.BytesToVector(inputSHA512[:])

// Verify: Compare with MSB-truncated input
storedBytes := l.VectorToBytes(vector)
expected := truncate.MSB(inputSHA512[:], precision)

if bytes.Equal(storedBytes, expected) {
    // Match!
}
```

## Package Structure

| Package | Purpose |
| ------- | ------- |
| `pkg/locus` | Spatial decomposition engine with `*big.Int` (unlimited precision) |
| `pkg/truncate` | MSB bit truncation utility |

## License

**Source Available + Commercial License Required**

1. **Non-Commercial Use:** Free for educational, non-profit, or personal open-source projects.
2. **Commercial Use:** Requires a Commercial License.

See [LICENSE.md](LICENSE.md) for full details.

## Prior Art

**Publication Date:** 8 December 2025  
**Conceived and Developed by:** Daniel Farias (https://www.linkedin.com/in/danielfv)  
**Classification:** Technical Specification / Prior Art Disclosure  
**Status:** Defensive Publication of Original Technology

See [PRIOR_ART_LOCUS.md](PRIOR_ART_LOCUS.md) for full details.
