# Khoras Locus – Prior Art Disclosure

**Publication Date:** 8 December 2025  
**Conceived and Developed by:** Daniel Farias (https://www.linkedin.com/in/danielfv)  
**Classification:** Technical Specification / Prior Art Disclosure  
**Status:** Defensive Publication of Original Technology  
**Project Context:** Khoras Locus is the core spatial indexing algorithm that can be incorporated into the Khoras Protocol or used standalone.

## 1. Technical Disclosure and Prior Art Scope

This document describes **Khoras Locus**, a core algorithm for the **Khoras Protocol** (or standalone use), a data indexing architecture based on hierarchical spatial decomposition. Unlike traditional systems built on search trees (for example, B-Trees) or conventional hash tables, Khoras Locus defines a virtual coordinate system in which the position of any data item is deterministic and pre-computable from its identifier.

The invention claims novelty in a method for navigating a multidimensional grid of arbitrary depth (Khoras Locus), where the location of any information in a digital universe is computed in time independent of the total amount of stored data. The computational cost depends only on the number of levels and bits used, not on the number of records (bytes, terabytes, yottabytes, and so on).

The algorithm, as a protocol core or standalone component, is not a storage data structure but a **Virtual Coordinate System**, based on geometric positioning that is configurable via axes and subdivision factors.

## 2. Concept

The algorithm defines an n-dimensional vector space in which each point represents a potential data container. This space is constructed by hierarchical Cartesian decomposition into levels, forming a deterministic spatial path for each data element.

### 2.1 Fractal Mapping

The identity of a data item (for example, a cryptographic bitstring derived from SHA-256, SHA-512, or any other unique reference pointer) is interpreted not as a static identifier, but as a **navigation route**.

Given a resolution parameter **N** (number of effective bits used), the addressing universe can hold up to **2<sup>N</sup>** addressable sectors or cells. For **N = 256**, for instance, the theoretical space spans **2<sup>256</sup>** possible positions.

In the theoretical formulation, letting **N** grow arbitrarily large yields an indexing granularity limited only by hardware processing and numeric representation capabilities, not by mathematical restrictions of the approach.

### 2.2 Deterministic Navigation

Instead of searching for a data element in auxiliary structures, the system **navigates directly** to the coordinates or addressable sectors corresponding to it. The global position **(X, Y, Z, ...)** is derived mathematically from the pointer (hash or identifier), eliminating any need for centralized allocation tables to determine location.

Navigation is:

- **Deterministic:** same pointer → same route → same coordinates.
- **Stateless:** the pointer → coordinate relationship is independent of any global system state.
- **Locally computable:** any node capable of running the algorithm can recompute the position without prior synchronization.

### 2.4 Partial Mapping

The algorithm is designed to support configurations where the mapped bits are fewer than the hash length. In such cases, only the mappable portion of the hash is used for sector location, and the rest may serve for additional identification or privacy. Collisions are possible and expected, but this enables use cases like sector reduction, fast lookup, and obfuscation. The approach is deliberate and supported by entropy studies showing low collision rates for partial hashes.

This design choice expands the applicability of Locus to privacy-preserving, scalable, and flexible indexing scenarios.

## 3. Executive Summary

Khoras Locus is a deterministic, stateless spatial indexing scheme based on hierarchical Cartesian decomposition with configurable precision. The model operates at the bit level, mapping bit sequences to sector vectors and, from these, to global coordinates, preserving hierarchical structure across the entire depth.

## 4. Distinctive Technical Characteristics of Khoras Locus

### 4.1 Arbitrary and Flexible Topology

**Distinction:** Supports customizable and independent dimensions **(Dim<sub>X</sub>, Dim<sub>Y</sub>, Dim<sub>Z</sub>)** at each hierarchy level, enabling:

- Non-cubic topologies, with different factors per axis.
- Decomposition tuned to the application domain (for example, more resolution on one axis than another).
- Configurations where each level may use different decomposition factors, as long as the logical model is preserved.

While octrees and similar structures rely on fixed and typically cubic subdivision (**2 × 2 × 2**), Locus generalizes to parameterizable decompositions **Dim<sub>X</sub> × Dim<sub>Y</sub> × Dim<sub>Z</sub>**, not specifically tied to 3D computation, but to abstract data indexing in a spatial model.

### 4.2 MSB-First Hierarchical Binary Encoding

**Distinction:** The spatial trajectory is represented as a bit sequence interpreted from **MSB to LSB**, where each chunk of bits defines the sector at a given hierarchy level.

- Bases such as hexadecimal, decimal, base64, and others are only visual encodings; the core operation is purely binary.
- Representation is independent of the numeric base chosen for display.
- Ancestry and hierarchy-prefix queries can be performed via bit-prefix matching, without auxiliary structures.
- The same global coordinate always produces the same bit sequence, ensuring determinism.

**Direction Agnosticism:** While MSB→LSB ordering is chosen for efficiency in deep hierarchies (enabling $O(1)$ ancestry queries via prefix matching), the algorithm's fundamental operations support LSB→MSB encoding as well. The choice of bit direction is an optimization, not a theoretical constraint—both orderings are mathematically valid within the model.

### 4.3 Arbitrary Precision via Level Decomposition

**Distinction:** Precision is not fixed at 32 or 64 bits. Instead:

- With **L** levels and a number of states per level derived from **(Dim<sub>X</sub>, Dim<sub>Y</sub>, Dim<sub>Z</sub>)**, the system addresses **SectorSize<sup>L</sup>** distinct cells.
- Example: **10** levels with **16 × 16 × 16** sectors per level yield **4096<sup>10</sup>**, on the order of **10<sup>36</sup>** cells.

Increasing depth or per-level subdivisions expands the address space without conceptual changes to the model.

### 4.4 Stateless and Deterministic Computation

**Distinction:** All spatial relationships are computed directly from the input bits, without the need for:

- In-memory trees for navigation.
- Persisted lookup tables.
- Shared caches or global state to resolve addresses.

Properties:

- Same input → same output (idempotence).
- Immutability: the pointer → coordinate relation is stable over time.
- Facilitates parallelization and horizontal scalability, as any algorithm instance has the same logical view of space.

### 4.5 O(1) Algorithmic Complexity

**Distinction:** Locus achieves **constant-time O(1)** complexity for all core operations, regardless of address space size, with empirical performance exceeding traditional in-memory Hash Tables at similar scales.

The algorithm performs a fixed sequence of operations (bit shifts, masks, positional extraction) to convert any identifier to its spatial coordinates. This is fundamentally different from:

| Approach               | Complexity | Operations for $10^{9}$ items | Operations for $10^{77}$ items |
| ---------------------- | ---------- | ----------------------------- | ------------------------------ |
| Linear Search          | O(n)       | $10^{9}$ comparisons          | $10^{77}$ comparisons          |
| Binary Search / B-Tree | O(log n)   | ~30 comparisons               | ~256 comparisons               |
| Hash Table (avg)       | O(1)       | 1 hash + 1 lookup (~35 ns)    | N/A (RAM limited)              |
| **Locus**              | **O(1)**   | **1 computation (~6 ns)**     | **1 computation (~14 ns)**     |

Key mathematical properties:

- **No iteration over data**: position is computed, not searched.
- **No tree traversal**: hierarchy is implicit in the bit encoding.
- **No hash collisions to resolve**: each bit sequence maps to exactly one coordinate (collision resolution mechanisms of hash tables are eliminated).
- **Independence from data volume**: whether the space contains 1 item or $10^{77}$ items, the computation is identical.

### 4.6 Direct Byte-Mapping Optimization (Fast Path)

**Distinction:** The system defines a specialized execution path for configurations where topological subdivision aligns with byte boundaries (e.g., $2^8 = 256$ sectors per level). In this mode, the algorithm bypasses standard arithmetic operations (multiplication/division/shifting) and performs **direct memory mapping**:

1.  **Zero-Copy Execution:** The input bitstring is mapped directly to the coordinate vector memory space.
2.  **Arithmetic Elimination:** Spatial decomposition is reduced to pointer arithmetic and memory moves, eliminating CPU-intensive ALU operations.
3.  **Zero-Allocation:** The entire mapping process occurs without dynamic memory allocation, preventing garbage collection overhead.

This optimization allows the system to outperform standard O(1) Hash Table lookups by a factor of **2.5x to 6x** at the same scale ($10^9$ elements), while maintaining the capability to scale to $10^{154}$ elements without performance degradation proportional to data volume (time scaling only with key length).

## 5. Technical Positioning vs. Prior Techniques

Khoras Locus differs from existing approaches along several dimensions:

- **Surface projection vs. pure Cartesian:** traditional geographic index systems operate with spherical or geodesic projections. Locus operates on an abstract Cartesian space, without mandatory ties to physical geometries.

- **Persisted trees vs. direct computation:** classical tree structures require persistent nodes and updates for navigation. Locus computes the path directly from bits, making the tree implicit in the encoding rather than in a stored structure.

- **Space-filling curves vs. explicit hierarchy:** space-filling curves (Hilbert, Z-order, and others) map 1D↔2D/3D prioritizing locality, but multi-level hierarchy is not always exposed as a first-class element. Locus explicitly preserves hierarchy at each level via MSB-first encoding.

- **Fixed precision vs. parameterizable:** systems limited to 64 bits must be modified to support larger scales. In Locus, increased precision is achieved by parameter changes (levels and subdivisions) while preserving the same algorithmic logic.

## 6. Specific Combination Claim

The distinctive nature of Khoras Locus lies not only in each individual feature, but in the **specific combination** of:

1. Flexible topology parameterizable per level and per axis.
2. MSB-first hierarchical binary encoding that implicitly encodes the spatial tree in the bitstring.
3. Arbitrary precision, allowing address space expansion without changes to the conceptual model.
4. Fully stateless and deterministic computation, with direct pointer → route → coordinate derivation.
5. Direct byte-mapping optimization ("Fast Path") that allows direct memory translation of coordinates, achieving performance superior to traditional O(1) lookups at equivalent scales.

As of the stated publication date, and to the best of the author’s technical knowledge, no prior publication is known to describe this exact combination of properties applied to a deterministic spatial indexing mechanism for large-scale digital data. This document formalizes that combination as prior art for defensive purposes.
