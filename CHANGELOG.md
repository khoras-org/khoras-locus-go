# Changelog

All notable changes to the Khoras Locus project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.1.0] - 2025-12-08

### Added

- **Core Locus Spatial Engine**
  - Arbitrary precision using `*big.Int` throughout
  - Customizable topology (DimensionX, DimensionY, DimensionZ, Levels)
  - MSB-first hierarchical binary encoding
  - Deterministic and stateless computation

- **Core Operations**
  - `BytesToVector`: Convert byte slices to coordinate paths
  - `VectorToBytes`: Reconstruct bytes from coordinate paths
  - `VectorToCell`: Convert path to linear cell index
  - `CellToVector`: Convert cell index back to path
  - `VectorToXYZ`: Convert path to global 3D coordinates
  - `XYZToVector`: Convert 3D coordinates back to path

- **Convenience**
  - `NewFromInt64`: Constructor accepting int64 for common use cases
  - `New`: Constructor accepting `*big.Int` for unlimited precision

- **Utilities**
  - `pkg/truncate`: MSB truncation for mixed-precision verification

### Documentation

- Complete README with architecture details and usage examples
- Prior Art disclosure (PRIOR_ART_LOCUS.md)
- Project governance (CONTRIBUTORS.md, LICENSE.md)

---

**Note:** Initial public release.
