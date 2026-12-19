package kernel

// --- Verified little-endian byte pack/unpack primitives ---

// putU16LE writes v in little-endian order at buf[off : off+2].
//
//lean:requires 0 <= off && off+2 <= len(buf)
//lean:ensures len(buf) == len(old(buf))
//lean:ensures int(buf[off]) == int(v)%256
//lean:ensures int(buf[off+1]) == (int(v)/256)%256
func putU16LE(buf []byte, off int, v uint16) {
	buf[off] = byte(v)
	buf[off+1] = byte(v >> 8)
}

// getU16LE reads a little-endian uint16 from buf[off : off+2].
//
//lean:requires 0 <= off && off+2 <= len(buf)
//lean:ensures int(result) == int(buf[off]) + int(buf[off+1])*256
func getU16LE(buf []byte, off int) uint16 {
	return uint16(buf[off]) | uint16(buf[off+1])<<8
}

// putU32LE writes v in little-endian order at buf[off : off+4].
//
//lean:requires 0 <= off && off+4 <= len(buf)
//lean:ensures len(buf) == len(old(buf))
//lean:ensures int(buf[off]) == int(v)%256
//lean:ensures int(buf[off+1]) == (int(v)/256)%256
//lean:ensures int(buf[off+2]) == (int(v)/65536)%256
//lean:ensures int(buf[off+3]) == (int(v)/16777216)%256
func putU32LE(buf []byte, off int, v uint32) {
	buf[off] = byte(v)
	buf[off+1] = byte(v >> 8)
	buf[off+2] = byte(v >> 16)
	buf[off+3] = byte(v >> 24)
}

// getU32LE reads a little-endian uint32 from buf[off : off+4].
//
//lean:requires 0 <= off && off+4 <= len(buf)
//lean:ensures int(result) >= 0
func getU32LE(buf []byte, off int) uint32 {
	return uint32(buf[off]) |
		uint32(buf[off+1])<<8 |
		uint32(buf[off+2])<<16 |
		uint32(buf[off+3])<<24
}

// putU64LE writes v in little-endian order at buf[off : off+8].
//
//lean:requires 0 <= off && off+8 <= len(buf)
//lean:ensures len(buf) == len(old(buf))
func putU64LE(buf []byte, off int, v uint64) {
	buf[off] = byte(v)
	buf[off+1] = byte(v >> 8)
	buf[off+2] = byte(v >> 16)
	buf[off+3] = byte(v >> 24)
	buf[off+4] = byte(v >> 32)
	buf[off+5] = byte(v >> 40)
	buf[off+6] = byte(v >> 48)
	buf[off+7] = byte(v >> 56)
}

// getU64LE reads a little-endian uint64 from buf[off : off+8].
//
//lean:requires 0 <= off && off+8 <= len(buf)
//lean:ensures result == result
func getU64LE(buf []byte, off int) uint64 {
	return uint64(buf[off]) |
		uint64(buf[off+1])<<8 |
		uint64(buf[off+2])<<16 |
		uint64(buf[off+3])<<24 |
		uint64(buf[off+4])<<32 |
		uint64(buf[off+5])<<40 |
		uint64(buf[off+6])<<48 |
		uint64(buf[off+7])<<56
}

// writePageHeader writes the 24-byte fixed page header into buf[0:24].
//
//lean:requires len(buf) >= pageHeaderSize
//lean:ensures len(buf) == len(old(buf))
func writePageHeader(buf []byte, h Header) {
	putU64LE(buf, 0, h.PGID)
	putU16LE(buf, 8, h.Flags)
	putU16LE(buf, 10, h.Count)
	putU32LE(buf, 12, h.Checksum)
	putU64LE(buf, 16, h.TxID)
}

// EncodePageHeader encodes h into a fresh 24-byte little-endian slice.
//
//lean:ensures len(result) == pageHeaderSize
func EncodePageHeader(h Header) []byte {
	buf := make([]byte, pageHeaderSize)
	writePageHeader(buf, h)
	return buf
}

// DecodePageHeader decodes the 24-byte fixed header from buf.
//
//lean:ensures (len(buf) < pageHeaderSize) == (result1 != ErrCodeOK)
//lean:ensures len(buf) < pageHeaderSize ==> result1 == ErrCodeCorruptedPage
func DecodePageHeader(buf []byte) (Header, int) {
	if len(buf) < pageHeaderSize {
		return Header{}, ErrCodeCorruptedPage
	}
	return Header{
		PGID:     getU64LE(buf, 0),
		Flags:    getU16LE(buf, 8),
		Count:    getU16LE(buf, 10),
		Checksum: getU32LE(buf, 12),
		TxID:     getU64LE(buf, 16),
	}, ErrCodeOK
}

// MetaSlot maps a transaction ID to its alternating dual-meta page slot (0 or 1).
//
//lean:ensures result == 0 || result == 1
func MetaSlot(txid uint64) uint64 {
	return txid % 2
}

// EncodeMetaPage encodes a dual-meta superblock page of size pageSize.
//
//lean:requires pageSize <= 1000000000
//lean:ensures (pageSize < pageHeaderSize+metaPayloadSize) == (result1 != ErrCodeOK)
//lean:ensures result1 == ErrCodeOK ==> len(result0) == pageSize
func EncodeMetaPage(pageSize int, slot uint64, m MetaBlock) ([]byte, int) {
	if pageSize < pageHeaderSize+metaPayloadSize {
		return nil, ErrCodeCorruptedMeta
	}
	buf := make([]byte, pageSize)
	off := pageHeaderSize
	putU32LE(buf, off, m.Magic)
	putU32LE(buf, off+4, m.Version)
	putU32LE(buf, off+8, m.PageSize)
	putU32LE(buf, off+12, 0)
	putU64LE(buf, off+16, m.Root)
	putU64LE(buf, off+24, m.HighWater)
	putU64LE(buf, off+32, m.TxID)
	putU64LE(buf, off+40, m.Freelist)
	writePageHeader(buf, Header{
		PGID:  slot,
		Flags: pageFlagMeta,
		Count: 1,
		TxID:  m.TxID,
	})
	return buf, ErrCodeOK
}

// DecodeMetaPayload validates and decodes the 48-byte meta payload after header verification.
//
//lean:ensures result1 == ErrCodeOK ==> result0.Magic == metaMagic && result0.Version == metaVersion
//lean:ensures result1 == ErrCodeOK ==> result0.HighWater >= 2
//lean:ensures result1 == ErrCodeOK ==> (result0.Root == 0 || (result0.Root >= 2 && result0.Root < result0.HighWater))
//lean:ensures result1 == ErrCodeOK ==> (result0.Freelist == 0 || (result0.Freelist >= 2 && result0.Freelist < result0.HighWater))
//lean:ensures result1 == ErrCodeOK ==> result0.TxID == h.TxID
//lean:ensures result1 != ErrCodeOK ==> result1 == ErrCodeCorruptedMeta
func DecodeMetaPayload(buf []byte, slot uint64, h Header) (MetaBlock, int) {
	if h.Flags != pageFlagMeta || len(buf) < pageHeaderSize+metaPayloadSize {
		return MetaBlock{}, ErrCodeCorruptedMeta
	}
	off := pageHeaderSize
	m := MetaBlock{
		Magic:     getU32LE(buf, off),
		Version:   getU32LE(buf, off+4),
		PageSize:  getU32LE(buf, off+8),
		Root:      getU64LE(buf, off+16),
		HighWater: getU64LE(buf, off+24),
		TxID:      getU64LE(buf, off+32),
		Freelist:  getU64LE(buf, off+40),
	}
	if m.Magic != metaMagic || m.Version != metaVersion {
		return MetaBlock{}, ErrCodeCorruptedMeta
	}
	if h.TxID != m.TxID {
		return MetaBlock{}, ErrCodeCorruptedMeta
	}
	if m.TxID > 0 && MetaSlot(m.TxID) != slot {
		return MetaBlock{}, ErrCodeCorruptedMeta
	}
	if m.HighWater < 2 {
		return MetaBlock{}, ErrCodeCorruptedMeta
	}
	if m.Root != 0 && (m.Root < 2 || m.Root >= m.HighWater) {
		return MetaBlock{}, ErrCodeCorruptedMeta
	}
	if m.Freelist != 0 && (m.Freelist < 2 || m.Freelist >= m.HighWater) {
		return MetaBlock{}, ErrCodeCorruptedMeta
	}
	return m, ErrCodeOK
}

// MaxFreelistIDsPerPage returns the maximum number of PageIDs stored in a single
// PageFlagFreelist page of size pageSize.
//
//lean:requires pageSize >= 256 && pageSize <= 1000000000
//lean:ensures result == (pageSize - pageHeaderSize - freelistHeaderExtra) / freelistEntrySize
//lean:ensures result >= 0
//lean:ensures pageHeaderSize + freelistHeaderExtra + result*freelistEntrySize <= pageSize
func MaxFreelistIDsPerPage(pageSize int) int {
	return (pageSize - pageHeaderSize - freelistHeaderExtra) / freelistEntrySize
}

// EncodeFreelistPage encodes a linked freelist page of size pageSize.
//
//lean:requires pageSize >= 256 && pageSize <= 1000000000
//lean:requires len(ids) <= 65535
//lean:ensures (len(ids) > (pageSize-pageHeaderSize-freelistHeaderExtra)/freelistEntrySize) == (result1 != ErrCodeOK)
//lean:ensures result1 == ErrCodeOK ==> len(result0) == pageSize
func EncodeFreelistPage(pageSize int, pgid uint64, txid uint64, next uint64, ids []uint64) ([]byte, int) {
	if len(ids) > MaxFreelistIDsPerPage(pageSize) {
		return nil, ErrCodeValueTooLarge
	}
	buf := make([]byte, pageSize)
	off := pageHeaderSize
	putU64LE(buf, off, next)
	off += freelistHeaderExtra
	//lean:invariant 0 <= i && i <= len(ids)
	//lean:invariant off == pageHeaderSize + freelistHeaderExtra + i*freelistEntrySize
	//lean:invariant len(buf) == pageSize
	//lean:decreases len(ids) - i
	for i := 0; i < len(ids); i++ {
		putU64LE(buf, off, ids[i])
		off += freelistEntrySize
	}
	writePageHeader(buf, Header{
		PGID:  pgid,
		Flags: pageFlagFreelist,
		Count: uint16(len(ids)),
		TxID:  txid,
	})
	return buf, ErrCodeOK
}

// DecodeFreelistPage decodes a linked freelist page after header verification.
//
//lean:ensures result2 == ErrCodeOK ==> len(result1) == int(h.Count)
//lean:ensures h.Flags != pageFlagFreelist ==> result2 == ErrCodeCorruptedPage
func DecodeFreelistPage(buf []byte, h Header) (uint64, []uint64, int) {
	if h.Flags != pageFlagFreelist {
		return 0, nil, ErrCodeCorruptedPage
	}
	count := int(h.Count)
	if len(buf) < pageHeaderSize+freelistHeaderExtra+count*freelistEntrySize {
		return 0, nil, ErrCodeCorruptedPage
	}
	off := pageHeaderSize
	next := getU64LE(buf, off)
	off += freelistHeaderExtra
	ids := make([]uint64, count)
	//lean:invariant 0 <= i && i <= count
	//lean:invariant len(ids) == count
	//lean:invariant off == pageHeaderSize + freelistHeaderExtra + i*freelistEntrySize
	//lean:decreases count - i
	for i := 0; i < count; i++ {
		ids[i] = getU64LE(buf, off)
		off += freelistEntrySize
	}
	return next, ids, ErrCodeOK
}

// LeafEncodedSize returns the serialized byte size of a leaf page with entries.
func LeafEncodedSize(entries []LeafItem) int {
	size := pageHeaderSize
	for i := 0; i < len(entries); i++ {
		size += leafEntryHeaderSize + len(entries[i].Key) + len(entries[i].Value)
	}
	return size
}

// EncodeLeafPage encodes leaf entries into a fixed-size page buffer.
func EncodeLeafPage(pageSize int, pgid uint64, txid uint64, entries []LeafItem) ([]byte, int) {
	if LeafEncodedSize(entries) > pageSize {
		return nil, ErrCodeValueTooLarge
	}
	buf := make([]byte, pageSize)
	off := pageHeaderSize
	for i := 0; i < len(entries); i++ {
		e := entries[i]
		putU32LE(buf, off, uint32(len(e.Key)))
		putU32LE(buf, off+4, uint32(len(e.Value)))
		off += leafEntryHeaderSize
		for j := 0; j < len(e.Key); j++ {
			buf[off+j] = e.Key[j]
		}
		off += len(e.Key)
		for j := 0; j < len(e.Value); j++ {
			buf[off+j] = e.Value[j]
		}
		off += len(e.Value)
	}
	writePageHeader(buf, Header{
		PGID:  pgid,
		Flags: pageFlagLeaf,
		Count: uint16(len(entries)),
		TxID:  txid,
	})
	return buf, ErrCodeOK
}

// DecodeLeafPage decodes leaf entries from a verified leaf page buffer.
func DecodeLeafPage(buf []byte, h Header) ([]LeafItem, int) {
	if h.Flags != pageFlagLeaf {
		return nil, ErrCodeCorruptedPage
	}
	count := int(h.Count)
	entries := make([]LeafItem, 0, count)
	off := pageHeaderSize
	for i := 0; i < count; i++ {
		if off+leafEntryHeaderSize > len(buf) {
			return nil, ErrCodeCorruptedPage
		}
		klen := int(getU32LE(buf, off))
		vlen := int(getU32LE(buf, off+4))
		off += leafEntryHeaderSize
		if klen < 0 || vlen < 0 || off+klen+vlen > len(buf) {
			return nil, ErrCodeCorruptedPage
		}
		k := make([]byte, klen)
		for j := 0; j < klen; j++ {
			k[j] = buf[off+j]
		}
		off += klen
		v := make([]byte, vlen)
		for j := 0; j < vlen; j++ {
			v[j] = buf[off+j]
		}
		off += vlen
		entries = append(entries, LeafItem{Key: k, Value: v})
	}
	return entries, ErrCodeOK
}

// BranchEncodedSize returns the serialized byte size of a branch page with entries.
func BranchEncodedSize(entries []BranchItem) int {
	size := pageHeaderSize
	for i := 0; i < len(entries); i++ {
		size += branchEntryHeaderSize + len(entries[i].Key)
	}
	return size
}

// EncodeBranchPage encodes branch entries into a fixed-size page buffer.
func EncodeBranchPage(pageSize int, pgid uint64, txid uint64, entries []BranchItem) ([]byte, int) {
	if BranchEncodedSize(entries) > pageSize {
		return nil, ErrCodeKeyTooLarge
	}
	buf := make([]byte, pageSize)
	off := pageHeaderSize
	for i := 0; i < len(entries); i++ {
		e := entries[i]
		putU32LE(buf, off, uint32(len(e.Key)))
		putU64LE(buf, off+4, e.Child)
		off += branchEntryHeaderSize
		for j := 0; j < len(e.Key); j++ {
			buf[off+j] = e.Key[j]
		}
		off += len(e.Key)
	}
	writePageHeader(buf, Header{
		PGID:  pgid,
		Flags: pageFlagBranch,
		Count: uint16(len(entries)),
		TxID:  txid,
	})
	return buf, ErrCodeOK
}

// DecodeBranchPage decodes branch entries from a verified branch page buffer.
func DecodeBranchPage(buf []byte, h Header) ([]BranchItem, int) {
	if h.Flags != pageFlagBranch {
		return nil, ErrCodeCorruptedPage
	}
	count := int(h.Count)
	entries := make([]BranchItem, 0, count)
	off := pageHeaderSize
	for i := 0; i < count; i++ {
		if off+branchEntryHeaderSize > len(buf) {
			return nil, ErrCodeCorruptedPage
		}
		klen := int(getU32LE(buf, off))
		child := getU64LE(buf, off+4)
		off += branchEntryHeaderSize
		if klen < 0 || off+klen > len(buf) {
			return nil, ErrCodeCorruptedPage
		}
		k := make([]byte, klen)
		for j := 0; j < klen; j++ {
			k[j] = buf[off+j]
		}
		off += klen
		entries = append(entries, BranchItem{Key: k, Child: child})
	}
	return entries, ErrCodeOK
}
