package kernel

const (
	pageFlagMeta     uint16 = 0x01
	pageFlagBranch   uint16 = 0x02
	pageFlagLeaf     uint16 = 0x04
	pageFlagFreelist uint16 = 0x08

	pageHeaderSize        = 24
	leafEntryHeaderSize   = 8
	branchEntryHeaderSize = 12

	metaMagic       uint32 = 0x47524B56 // "GRKV"
	metaVersion     uint32 = 1
	metaPayloadSize        = 48

	freelistHeaderExtra = 8
	freelistEntrySize   = 8

	commitPhaseIdle        uint8 = 0
	commitPhaseActive      uint8 = 1
	commitPhaseDataWritten uint8 = 2
	commitPhaseDataSynced  uint8 = 3
	commitPhaseMetaWritten uint8 = 4
)

const (
	ErrCodeOK            = 0
	ErrCodeCorruptedMeta = 1
	ErrCodeCorruptedPage = 2
	ErrCodeValueTooLarge = 3
	ErrCodeKeyTooLarge   = 4
)

// Header is the self-contained 24-byte fixed on-disk page header verified by go2lean.
type Header struct {
	PGID     uint64
	Flags    uint16
	Count    uint16
	Checksum uint32
	TxID     uint64
}

// MetaBlock is the self-contained dual-meta superblock verified by go2lean.
type MetaBlock struct {
	Magic     uint32
	Version   uint32
	PageSize  uint32
	Root      uint64
	HighWater uint64
	TxID      uint64
	Freelist  uint64
}

// LeafItem is a key-value entry in a B+Tree leaf page.
type LeafItem struct {
	Key   []byte
	Value []byte
}

// BranchItem is a separator key and child PageID in a B+Tree branch page.
type BranchItem struct {
	Key   []byte
	Child uint64
}
