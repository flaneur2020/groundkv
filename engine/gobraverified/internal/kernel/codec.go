package kernel

// putU16LE writes v in little-endian order into buf[off:off+2].
//
//@ requires 0 <= off && off + 2 <= len(buf)
//@ requires 0 <= v && v < 65536
//@ preserves forall i int :: 0 <= i && i < len(buf) ==> acc(&buf[i])
//@ ensures buf[off] == byte(v % 256)
//@ ensures buf[off+1] == byte((v / 256) % 256)
//@ ensures forall i int :: 0 <= i && i < len(buf) && i != off && i != off+1 ==> buf[i] == old(buf[i])
//@ decreases
func putU16LE(buf []byte, off int, v uint16) {
	buf[off] = byte(v % 256)
	buf[off+1] = byte((v / 256) % 256)
}

// getU16LE reads a little-endian uint16 from buf[off:off+2].
//
//@ requires 0 <= off && off + 2 <= len(buf)
//@ preserves forall i int :: 0 <= i && i < len(buf) ==> acc(&buf[i], 1/8)
//@ requires forall i int :: off <= i && i < off + 2 ==> 0 <= buf[i] && buf[i] < 256
//@ ensures res == uint16(buf[off]) + uint16(buf[off+1])*256
//@ ensures 0 <= res && res < 65536
//@ decreases
func getU16LE(buf []byte, off int) (res uint16) {
	return uint16(buf[off]) + uint16(buf[off+1])*256
}

// putU32LE writes v in little-endian order into buf[off:off+4].
//
//@ requires 0 <= off && off + 4 <= len(buf)
//@ requires 0 <= v && v < 4294967296
//@ preserves forall i int :: 0 <= i && i < len(buf) ==> acc(&buf[i])
//@ ensures buf[off] == byte(v % 256)
//@ ensures buf[off+1] == byte((v / 256) % 256)
//@ ensures buf[off+2] == byte((v / 65536) % 256)
//@ ensures buf[off+3] == byte((v / 16777216) % 256)
//@ ensures forall i int :: 0 <= i && i < len(buf) && (i < off || i >= off+4) ==> buf[i] == old(buf[i])
//@ decreases
func putU32LE(buf []byte, off int, v uint32) {
	buf[off] = byte(v % 256)
	buf[off+1] = byte((v / 256) % 256)
	buf[off+2] = byte((v / 65536) % 256)
	buf[off+3] = byte((v / 16777216) % 256)
}

// getU32LE reads a little-endian uint32 from buf[off:off+4].
//
//@ requires 0 <= off && off + 4 <= len(buf)
//@ preserves forall i int :: 0 <= i && i < len(buf) ==> acc(&buf[i], 1/8)
//@ requires forall i int :: off <= i && i < off + 4 ==> 0 <= buf[i] && buf[i] < 256
//@ ensures res == uint32(buf[off]) + uint32(buf[off+1])*256 + uint32(buf[off+2])*65536 + uint32(buf[off+3])*16777216
//@ ensures 0 <= res && res < 4294967296
//@ decreases
func getU32LE(buf []byte, off int) (res uint32) {
	return uint32(buf[off]) +
		uint32(buf[off+1])*256 +
		uint32(buf[off+2])*65536 +
		uint32(buf[off+3])*16777216
}

// putU64LE writes v in little-endian order into buf[off:off+8].
//
//@ requires 0 <= off && off + 8 <= len(buf)
//@ requires 0 <= v
//@ preserves forall i int :: 0 <= i && i < len(buf) ==> acc(&buf[i])
//@ ensures buf[off] == byte(v % 256)
//@ ensures buf[off+1] == byte((v / 256) % 256)
//@ ensures buf[off+2] == byte((v / 65536) % 256)
//@ ensures buf[off+3] == byte((v / 16777216) % 256)
//@ ensures buf[off+4] == byte((v / 4294967296) % 256)
//@ ensures buf[off+5] == byte((v / 1099511627776) % 256)
//@ ensures buf[off+6] == byte((v / 281474976710656) % 256)
//@ ensures buf[off+7] == byte((v / 72057594037927936) % 256)
//@ ensures forall i int :: 0 <= i && i < len(buf) && (i < off || i >= off+8) ==> buf[i] == old(buf[i])
//@ decreases
func putU64LE(buf []byte, off int, v uint64) {
	buf[off] = byte(v % 256)
	buf[off+1] = byte((v / 256) % 256)
	buf[off+2] = byte((v / 65536) % 256)
	buf[off+3] = byte((v / 16777216) % 256)
	buf[off+4] = byte((v / 4294967296) % 256)
	buf[off+5] = byte((v / 1099511627776) % 256)
	buf[off+6] = byte((v / 281474976710656) % 256)
	buf[off+7] = byte((v / 72057594037927936) % 256)
}

// getU64LE reads a little-endian uint64 from buf[off:off+8].
//
//@ requires 0 <= off && off + 8 <= len(buf)
//@ preserves forall i int :: 0 <= i && i < len(buf) ==> acc(&buf[i], 1/8)
//@ requires forall i int :: off <= i && i < off + 8 ==> 0 <= buf[i] && buf[i] < 256
//@ ensures res == uint64(buf[off]) + uint64(buf[off+1])*256 + uint64(buf[off+2])*65536 + uint64(buf[off+3])*16777216 + uint64(buf[off+4])*4294967296 + uint64(buf[off+5])*1099511627776 + uint64(buf[off+6])*281474976710656 + uint64(buf[off+7])*72057594037927936
//@ ensures res >= 0
//@ decreases
func getU64LE(buf []byte, off int) (res uint64) {
	return uint64(buf[off]) +
		uint64(buf[off+1])*256 +
		uint64(buf[off+2])*65536 +
		uint64(buf[off+3])*16777216 +
		uint64(buf[off+4])*4294967296 +
		uint64(buf[off+5])*1099511627776 +
		uint64(buf[off+6])*281474976710656 +
		uint64(buf[off+7])*72057594037927936
}

// writePageHeader writes a 24-byte page header into buf[0:24].
//
//@ requires len(buf) >= PageHeaderSize
//@ requires 0 <= h.PGID && 0 <= h.TxID
//@ requires 0 <= h.Flags && h.Flags < 65536
//@ requires 0 <= h.Count && h.Count < 65536
//@ requires 0 <= h.Checksum && h.Checksum < 4294967296
//@ preserves forall i int :: 0 <= i && i < len(buf) ==> acc(&buf[i])
//@ ensures forall i int :: PageHeaderSize <= i && i < len(buf) ==> buf[i] == old(buf[i])
//@ decreases
func writePageHeader(buf []byte, h Header) {
	putU64LE(buf, 0, h.PGID)
	putU16LE(buf, 8, h.Flags)
	putU16LE(buf, 10, h.Count)
	putU32LE(buf, 12, h.Checksum)
	putU64LE(buf, 16, h.TxID)
}

// EncodePageHeader encodes h into a fresh 24-byte slice.
//
//@ requires 0 <= h.PGID && 0 <= h.TxID
//@ requires 0 <= h.Flags && h.Flags < 65536
//@ requires 0 <= h.Count && h.Count < 65536
//@ requires 0 <= h.Checksum && h.Checksum < 4294967296
//@ ensures len(buf) == PageHeaderSize
//@ ensures forall i int :: 0 <= i && i < len(buf) ==> acc(&buf[i])
//@ decreases
func EncodePageHeader(h Header) (buf []byte) {
	buf = make([]byte, PageHeaderSize)
	writePageHeader(buf, h)
	return buf
}

// DecodePageHeader decodes the 24-byte page header from buf.
//
//@ preserves forall i int :: 0 <= i && i < len(buf) ==> acc(&buf[i], 1/2)
//@ requires forall i int :: 0 <= i && i < len(buf) ==> 0 <= buf[i] && buf[i] < 256
//@ ensures len(buf) < PageHeaderSize ==> errCode == ErrCodeCorruptedPage
//@ ensures len(buf) >= PageHeaderSize ==> errCode == ErrCodeOK
//@ decreases
func DecodePageHeader(buf []byte) (h Header, errCode int) {
	if len(buf) < PageHeaderSize {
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

// MetaSlot returns the dual-meta page slot (0 for even TxID, 1 for odd TxID).
//
//@ requires txid >= 0
//@ ensures slot == 0 || slot == 1
//@ ensures (txid % 2 == 0) == (slot == 0)
//@ decreases
func MetaSlot(txid uint64) (slot uint64) {
	return txid % 2
}

// EncodeMetaPage encodes a meta page of size pageSize for the given slot (0 or 1).
//
//@ requires pageSize >= MinPageSize && pageSize <= 1048576
//@ requires slot == 0 || slot == 1
//@ requires 0 <= m.Magic && m.Magic < 4294967296
//@ requires 0 <= m.Version && m.Version < 4294967296
//@ requires 0 <= m.PageSize && m.PageSize < 4294967296
//@ requires 0 <= m.Root && 0 <= m.HighWater && 0 <= m.TxID && 0 <= m.Freelist
//@ ensures len(buf) == pageSize
//@ ensures forall i int :: 0 <= i && i < len(buf) ==> acc(&buf[i])
//@ decreases
func EncodeMetaPage(pageSize int, slot uint64, m MetaBlock) (buf []byte) {
	buf = make([]byte, pageSize)
	writePageHeader(buf, Header{
		PGID:  slot,
		Flags: PageFlagMeta,
		Count: 0,
		TxID:  m.TxID,
	})
	off := PageHeaderSize
	putU32LE(buf, off, m.Magic)
	putU32LE(buf, off+4, m.Version)
	putU32LE(buf, off+8, m.PageSize)
	putU64LE(buf, off+16, m.Root)
	putU64LE(buf, off+24, m.HighWater)
	putU64LE(buf, off+32, m.TxID)
	putU64LE(buf, off+40, m.Freelist)
	return buf
}

// DecodeMetaPayload validates and decodes the meta payload from a full page buffer.
//
//@ preserves forall i int :: 0 <= i && i < len(buf) ==> acc(&buf[i], 1/2)
//@ requires forall i int :: 0 <= i && i < len(buf) ==> 0 <= buf[i] && buf[i] < 256
//@ ensures len(buf) < PageHeaderSize + MetaPayloadSz ==> errCode == ErrCodeCorruptedMeta
//@ ensures errCode == ErrCodeOK || errCode == ErrCodeCorruptedMeta
//@ ensures errCode == ErrCodeOK ==> h.Flags == PageFlagMeta && m.Magic == MetaMagic && m.Version == FormatVersion && m.TxID == h.TxID && (m.TxID == 0 || m.TxID % 2 == slot) && m.HighWater >= 2
//@ decreases
func DecodeMetaPayload(buf []byte, slot uint64, h Header) (m MetaBlock, errCode int) {
	if h.Flags != PageFlagMeta || len(buf) < PageHeaderSize+MetaPayloadSz {
		return MetaBlock{}, ErrCodeCorruptedMeta
	}
	off := PageHeaderSize
	m = MetaBlock{
		Magic:     getU32LE(buf, off),
		Version:   getU32LE(buf, off+4),
		PageSize:  getU32LE(buf, off+8),
		Root:      getU64LE(buf, off+16),
		HighWater: getU64LE(buf, off+24),
		TxID:      getU64LE(buf, off+32),
		Freelist:  getU64LE(buf, off+40),
	}
	if m.Magic != MetaMagic || m.Version != FormatVersion {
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

// MaxFreelistIDsPerPage returns the maximum number of uint64 page IDs that fit
// in a single freelist page of size pageSize.
//
//@ requires pageSize >= MinPageSize && pageSize <= 1048576
//@ ensures n >= 0
//@ ensures PageHeaderSize + 8 + n * 8 <= pageSize
//@ ensures n == (pageSize - PageHeaderSize - 8) / 8
//@ decreases
func MaxFreelistIDsPerPage(pageSize int) (n int) {
	return (pageSize - PageHeaderSize - 8) / 8
}

// EncodeFreelistPage encodes a single freelist chain page.
//
//@ requires pageSize >= MinPageSize && pageSize <= 1048576
//@ requires 0 <= pgid && 0 <= txid && 0 <= next
//@ preserves forall i int :: 0 <= i && i < len(ids) ==> acc(&ids[i], 1/2)
//@ requires forall i int :: 0 <= i && i < len(ids) ==> ids[i] >= 0
//@ ensures errCode == ErrCodeOK || errCode == ErrCodeValueTooLarge
//@ ensures len(ids) > (pageSize - PageHeaderSize - 8) / 8 ==> errCode == ErrCodeValueTooLarge
//@ ensures errCode == ErrCodeOK ==> len(buf) == pageSize && (forall i int :: 0 <= i && i < len(buf) ==> acc(&buf[i]))
//@ decreases
func EncodeFreelistPage(pageSize int, pgid, txid, next uint64, ids []uint64) (buf []byte, errCode int) {
	maxIDs := MaxFreelistIDsPerPage(pageSize)
	if len(ids) > maxIDs || len(ids) > 65535 {
		return nil, ErrCodeValueTooLarge
	}
	buf = make([]byte, pageSize)
	writePageHeader(buf, Header{
		PGID:  pgid,
		Flags: PageFlagFreelist,
		Count: uint16(len(ids)),
		TxID:  txid,
	})
	putU64LE(buf, PageHeaderSize, next)
	//@ invariant 0 <= i && i <= len(ids)
	//@ invariant len(buf) == pageSize
	//@ invariant forall k int :: 0 <= k && k < len(ids) ==> acc(&ids[k], 1/4)
	//@ invariant forall k int :: 0 <= k && k < len(ids) ==> ids[k] >= 0
	//@ invariant forall k int :: 0 <= k && k < len(buf) ==> acc(&buf[k])
	//@ decreases len(ids) - i
	for i := 0; i < len(ids); i++ {
		putU64LE(buf, PageHeaderSize+8+i*8, ids[i])
	}
	return buf, ErrCodeOK
}

// DecodeFreelistPage decodes the next pointer and page IDs from a freelist page.
//
//@ preserves forall i int :: 0 <= i && i < len(buf) ==> acc(&buf[i], 1/2)
//@ requires forall i int :: 0 <= i && i < len(buf) ==> 0 <= buf[i] && buf[i] < 256
//@ requires 0 <= h.Count && h.Count < 65536
//@ ensures errCode == ErrCodeOK || errCode == ErrCodeCorruptedPage
//@ ensures errCode == ErrCodeOK ==> h.Flags == PageFlagFreelist && len(ids) == int(h.Count) && (forall i int :: 0 <= i && i < len(ids) ==> acc(&ids[i]))
//@ decreases
func DecodeFreelistPage(buf []byte, h Header) (next uint64, ids []uint64, errCode int) {
	if h.Flags != PageFlagFreelist || len(buf) < PageHeaderSize+8 {
		return 0, nil, ErrCodeCorruptedPage
	}
	count := int(h.Count)
	if PageHeaderSize+8+count*8 > len(buf) {
		return 0, nil, ErrCodeCorruptedPage
	}
	next = getU64LE(buf, PageHeaderSize)
	ids = make([]uint64, count)
	//@ invariant 0 <= i && i <= count
	//@ invariant len(ids) == count
	//@ invariant forall k int :: 0 <= k && k < len(buf) ==> acc(&buf[k], 1/4)
	//@ invariant forall k int :: 0 <= k && k < len(buf) ==> 0 <= buf[k] && buf[k] < 256
	//@ invariant forall k int :: 0 <= k && k < len(ids) ==> acc(&ids[k])
	//@ decreases count - i
	for i := 0; i < count; i++ {
		ids[i] = getU64LE(buf, PageHeaderSize+8+i*8)
	}
	return next, ids, ErrCodeOK
}
