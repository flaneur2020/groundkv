package kernel

func cloneBytes(b []byte) []byte {
	if b == nil {
		return nil
	}
	out := make([]byte, len(b))
	copy(out, b)
	return out
}

// LeafGet looks up key in strictly sorted leaf entries and returns a fresh copy
// of its value if present.
func LeafGet(entries []LeafItem, key []byte) ([]byte, bool) {
	idx := LeafFindIndex(entries, key)
	if idx < len(entries) && CompareBytes(entries[idx].Key, key) == 0 {
		return cloneBytes(entries[idx].Value), true
	}
	return nil, false
}

// LeafPut inserts or updates key -> value in strictly sorted leaf entries.
func LeafPut(entries []LeafItem, key, value []byte) []LeafItem {
	idx := LeafFindIndex(entries, key)
	if idx < len(entries) && CompareBytes(entries[idx].Key, key) == 0 {
		out := make([]LeafItem, len(entries))
		copy(out, entries)
		out[idx] = LeafItem{Key: cloneBytes(entries[idx].Key), Value: cloneBytes(value)}
		return out
	}
	out := make([]LeafItem, 0, len(entries)+1)
	out = append(out, entries[:idx]...)
	out = append(out, LeafItem{Key: cloneBytes(key), Value: cloneBytes(value)})
	out = append(out, entries[idx:]...)
	return out
}

// LeafDelete removes key from strictly sorted leaf entries if present.
func LeafDelete(entries []LeafItem, key []byte) ([]LeafItem, bool) {
	idx := LeafFindIndex(entries, key)
	if idx >= len(entries) || CompareBytes(entries[idx].Key, key) != 0 {
		return entries, false
	}
	out := make([]LeafItem, 0, len(entries)-1)
	out = append(out, entries[:idx]...)
	out = append(out, entries[idx+1:]...)
	return out, true
}

// SplitLeafEntries partitions leaf entries into chunks that fit within pageSize
// and optional maxKeys (> 0), using Gobra-verified FindBestSplitMid (2-way) and
// NextGreedyChunkEnd (multi-way fallback).
func SplitLeafEntries(entries []LeafItem, pageSize, maxKeys int) [][]LeafItem {
	if len(entries) <= 1 {
		return [][]LeafItem{entries}
	}
	itemBytes := make([]int, len(entries))
	for i, e := range entries {
		itemBytes[i] = LeafHeaderSize + len(e.Key) + len(e.Value)
	}
	if mid := FindBestSplitMid(itemBytes, pageSize, maxKeys); mid > 0 {
		return [][]LeafItem{entries[:mid], entries[mid:]}
	}
	var chunks [][]LeafItem
	for start := 0; start < len(entries); {
		end := NextGreedyChunkEnd(itemBytes, start, pageSize, maxKeys)
		chunks = append(chunks, entries[start:end])
		start = end
	}
	return chunks
}

// SplitBranchEntries partitions branch entries into chunks that fit within pageSize
// and optional maxKeys (> 0), using Gobra-verified FindBestSplitMid and NextGreedyChunkEnd.
func SplitBranchEntries(entries []BranchItem, pageSize, maxKeys int) [][]BranchItem {
	if len(entries) <= 1 {
		return [][]BranchItem{entries}
	}
	itemBytes := make([]int, len(entries))
	for i, e := range entries {
		itemBytes[i] = BranchHeaderSize + len(e.Key)
	}
	if mid := FindBestSplitMid(itemBytes, pageSize, maxKeys); mid > 0 {
		return [][]BranchItem{entries[:mid], entries[mid:]}
	}
	var chunks [][]BranchItem
	for start := 0; start < len(entries); {
		end := NextGreedyChunkEnd(itemBytes, start, pageSize, maxKeys)
		chunks = append(chunks, entries[start:end])
		start = end
	}
	return chunks
}

// LeafEncodedSize returns the serialized byte size of a leaf page with entries.
func LeafEncodedSize(entries []LeafItem) int {
	size := PageHeaderSize
	for i := 0; i < len(entries); i++ {
		size += LeafHeaderSize + len(entries[i].Key) + len(entries[i].Value)
	}
	return size
}

// EncodeLeafPage encodes leaf entries into a fixed-size page buffer.
func EncodeLeafPage(pageSize int, pgid, txid uint64, entries []LeafItem) ([]byte, int) {
	if LeafEncodedSize(entries) > pageSize {
		return nil, ErrCodeValueTooLarge
	}
	buf := make([]byte, pageSize)
	off := PageHeaderSize
	for i := 0; i < len(entries); i++ {
		e := entries[i]
		putU32LE(buf, off, uint32(len(e.Key)))
		putU32LE(buf, off+4, uint32(len(e.Value)))
		off += LeafHeaderSize
		copy(buf[off:], e.Key)
		off += len(e.Key)
		copy(buf[off:], e.Value)
		off += len(e.Value)
	}
	writePageHeader(buf, Header{
		PGID:  pgid,
		Flags: PageFlagLeaf,
		Count: uint16(len(entries)),
		TxID:  txid,
	})
	return buf, ErrCodeOK
}

// DecodeLeafPage decodes leaf entries from a verified leaf page buffer.
func DecodeLeafPage(buf []byte, h Header) ([]LeafItem, int) {
	if h.Flags != PageFlagLeaf {
		return nil, ErrCodeCorruptedPage
	}
	count := int(h.Count)
	entries := make([]LeafItem, 0, count)
	off := PageHeaderSize
	for i := 0; i < count; i++ {
		if off+LeafHeaderSize > len(buf) {
			return nil, ErrCodeCorruptedPage
		}
		klen := int(getU32LE(buf, off))
		vlen := int(getU32LE(buf, off+4))
		off += LeafHeaderSize
		if klen < 0 || vlen < 0 || off+klen+vlen > len(buf) {
			return nil, ErrCodeCorruptedPage
		}
		k := make([]byte, klen)
		copy(k, buf[off:off+klen])
		off += klen
		v := make([]byte, vlen)
		copy(v, buf[off:off+vlen])
		off += vlen
		entries = append(entries, LeafItem{Key: k, Value: v})
	}
	return entries, ErrCodeOK
}

// BranchEncodedSize returns the serialized byte size of a branch page with entries.
func BranchEncodedSize(entries []BranchItem) int {
	size := PageHeaderSize
	for i := 0; i < len(entries); i++ {
		size += BranchHeaderSize + len(entries[i].Key)
	}
	return size
}

// EncodeBranchPage encodes branch entries into a fixed-size page buffer.
func EncodeBranchPage(pageSize int, pgid, txid uint64, entries []BranchItem) ([]byte, int) {
	if BranchEncodedSize(entries) > pageSize {
		return nil, ErrCodeKeyTooLarge
	}
	buf := make([]byte, pageSize)
	off := PageHeaderSize
	for i := 0; i < len(entries); i++ {
		e := entries[i]
		putU32LE(buf, off, uint32(len(e.Key)))
		putU64LE(buf, off+4, e.Child)
		off += BranchHeaderSize
		copy(buf[off:], e.Key)
		off += len(e.Key)
	}
	writePageHeader(buf, Header{
		PGID:  pgid,
		Flags: PageFlagBranch,
		Count: uint16(len(entries)),
		TxID:  txid,
	})
	return buf, ErrCodeOK
}

// DecodeBranchPage decodes branch entries from a verified branch page buffer.
func DecodeBranchPage(buf []byte, h Header) ([]BranchItem, int) {
	if h.Flags != PageFlagBranch {
		return nil, ErrCodeCorruptedPage
	}
	count := int(h.Count)
	entries := make([]BranchItem, 0, count)
	off := PageHeaderSize
	for i := 0; i < count; i++ {
		if off+BranchHeaderSize > len(buf) {
			return nil, ErrCodeCorruptedPage
		}
		klen := int(getU32LE(buf, off))
		child := getU64LE(buf, off+4)
		off += BranchHeaderSize
		if klen < 0 || off+klen > len(buf) {
			return nil, ErrCodeCorruptedPage
		}
		k := make([]byte, klen)
		copy(k, buf[off:off+klen])
		off += klen
		entries = append(entries, BranchItem{Key: k, Child: child})
	}
	return entries, ErrCodeOK
}
