// Package kernel contains GroundKV's Gobra-verified pure-Go storage kernel.
//
// All specifications, loop invariants, permission assertions, and termination
// measures are embedded directly in Go comment annotations (`//@` and `/*@ ... @*/`)
// so the package compiles natively with standard `go build` while being verified
// directly by ETH Zurich's Gobra (Viper/Z3).
package kernel

// Error codes returned by verified decoders and encoders.
const (
	ErrCodeOK            = 0
	ErrCodeCorruptedMeta = 1
	ErrCodeCorruptedPage = 2
	ErrCodeValueTooLarge = 3
	ErrCodeKeyTooLarge   = 4
)

// On-disk format constants matching engine/core.
const (
	MetaMagic      uint32 = 0x47524B56 // "GRKV"
	FormatVersion  uint32 = 1
	PageHeaderSize        = 24
	MetaPayloadSz         = 48
	MinPageSize           = 256

	PageFlagMeta     uint16 = 0x01
	PageFlagBranch   uint16 = 0x02
	PageFlagLeaf     uint16 = 0x04
	PageFlagFreelist uint16 = 0x08

	LeafHeaderSize   = 8
	BranchHeaderSize = 12
)

// 4-phase commit state machine tags matching engine/core.CommitPhase.
const (
	CommitPhaseIdle        uint8 = 0
	CommitPhaseActive      uint8 = 1
	CommitPhaseDataWritten uint8 = 2
	CommitPhaseDataSynced  uint8 = 3
	CommitPhaseMetaWritten uint8 = 4
)

// Header mirrors core.PageHeader using only primitive Go fields.
type Header struct {
	PGID     uint64
	Flags    uint16
	Count    uint16
	Checksum uint32
	TxID     uint64
}

// MetaBlock mirrors core.Meta using only primitive Go fields.
type MetaBlock struct {
	Magic     uint32
	Version   uint32
	PageSize  uint32
	Root      uint64
	HighWater uint64
	TxID      uint64
	Freelist  uint64
}

// LeafItem mirrors core.LeafEntry.
type LeafItem struct {
	Key   []byte
	Value []byte
}

// BranchItem mirrors core.BranchEntry.
type BranchItem struct {
	Key   []byte
	Child uint64
}
