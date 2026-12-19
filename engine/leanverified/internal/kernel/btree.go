package kernel

import "bytes"

func cloneBytes(b []byte) []byte {
	out := make([]byte, len(b))
	for i := 0; i < len(b); i++ {
		out[i] = b[i]
	}
	return out
}

// LeafFindIndex returns the smallest index i in [0, len(entries)] such that
// entries[i].Key >= key (or len(entries) if all keys are strictly smaller).
//
//lean:requires forall i, j int :: 0 <= i && i < j && j < len(entries) ==> bytes.Compare(entries[i].Key, entries[j].Key) < 0
//lean:ensures 0 <= result && result <= len(entries)
//lean:ensures forall i int :: 0 <= i && i < result ==> bytes.Compare(entries[i].Key, key) < 0
//lean:ensures forall i int :: result <= i && i < len(entries) ==> bytes.Compare(entries[i].Key, key) >= 0
func LeafFindIndex(entries []LeafItem, key []byte) int {
	lo := 0
	hi := len(entries)
	//lean:invariant 0 <= lo && lo <= hi && hi <= len(entries)
	//lean:invariant forall i int :: 0 <= i && i < lo ==> bytes.Compare(entries[i].Key, key) < 0
	//lean:invariant forall i int :: hi <= i && i < len(entries) ==> bytes.Compare(entries[i].Key, key) >= 0
	//lean:decreases hi - lo
	for lo < hi {
		mid := lo + (hi-lo)/2
		if bytes.Compare(entries[mid].Key, key) < 0 {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo
}

// BranchChildIndex returns the child index for key using BoltDB's convention:
// the largest index i where entries[i].Key <= key, clamped to 0 if key < entries[0].Key.
//
//lean:requires len(entries) > 0
//lean:requires forall i, j int :: 0 <= i && i < j && j < len(entries) ==> bytes.Compare(entries[i].Key, entries[j].Key) < 0
//lean:ensures 0 <= result && result < len(entries)
//lean:ensures result > 0 ==> bytes.Compare(entries[result].Key, key) <= 0
//lean:ensures result+1 < len(entries) ==> bytes.Compare(entries[result+1].Key, key) > 0
func BranchChildIndex(entries []BranchItem, key []byte) int {
	lo := 0
	hi := len(entries)
	//lean:invariant 0 <= lo && lo <= hi && hi <= len(entries)
	//lean:invariant forall i int :: 0 <= i && i < lo ==> bytes.Compare(entries[i].Key, key) <= 0
	//lean:invariant forall i int :: hi <= i && i < len(entries) ==> bytes.Compare(entries[i].Key, key) > 0
	//lean:decreases hi - lo
	for lo < hi {
		mid := lo + (hi-lo)/2
		if bytes.Compare(entries[mid].Key, key) <= 0 {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo == 0 {
		return 0
	}
	return lo - 1
}

// LeafGet looks up key in strictly sorted leaf entries and returns a fresh copy
// of its value if present.
func LeafGet(entries []LeafItem, key []byte) ([]byte, bool) {
	idx := LeafFindIndex(entries, key)
	if idx < len(entries) && bytes.Equal(entries[idx].Key, key) {
		return cloneBytes(entries[idx].Value), true
	}
	return nil, false
}

// LeafPut inserts or updates key -> value in strictly sorted leaf entries.
func LeafPut(entries []LeafItem, key, value []byte) []LeafItem {
	idx := LeafFindIndex(entries, key)
	if idx < len(entries) && bytes.Equal(entries[idx].Key, key) {
		out := make([]LeafItem, len(entries))
		copy(out, entries)
		out[idx] = LeafItem{Key: cloneBytes(entries[idx].Key), Value: cloneBytes(value)}
		return out
	}
	out := make([]LeafItem, 0, len(entries)+1)
	for i := 0; i < idx; i++ {
		out = append(out, entries[i])
	}
	out = append(out, LeafItem{Key: cloneBytes(key), Value: cloneBytes(value)})
	for i := idx; i < len(entries); i++ {
		out = append(out, entries[i])
	}
	return out
}

// LeafDelete removes key from strictly sorted leaf entries if present.
func LeafDelete(entries []LeafItem, key []byte) ([]LeafItem, bool) {
	idx := LeafFindIndex(entries, key)
	if idx >= len(entries) || !bytes.Equal(entries[idx].Key, key) {
		return entries, false
	}
	out := make([]LeafItem, 0, len(entries)-1)
	for i := 0; i < idx; i++ {
		out = append(out, entries[i])
	}
	for i := idx + 1; i < len(entries); i++ {
		out = append(out, entries[i])
	}
	return out, true
}

// FindBestSplitMid finds the most balanced 2-way split index mid in [1, len(itemBytes)-1]
// where both halves fit within pageSize (including pageHeaderSize) and optional
// maxKeys (> 0), or returns -1 if no 2-way split fits.
//
//lean:requires pageSize >= 256 && pageSize <= 1000000000
//lean:requires maxKeys >= 0 && maxKeys <= 1000000000
//lean:requires len(itemBytes) <= 100000
//lean:requires forall i int :: 0 <= i && i < len(itemBytes) ==> 0 <= itemBytes[i] && itemBytes[i] <= pageSize
//lean:ensures result == -1 || (1 <= result && result < len(itemBytes))
//lean:ensures result > 0 && maxKeys > 0 ==> result <= maxKeys && len(itemBytes)-result <= maxKeys
func FindBestSplitMid(itemBytes []int, pageSize, maxKeys int) int {
	total := pageHeaderSize
	//lean:invariant 0 <= i && i <= len(itemBytes)
	//lean:invariant pageHeaderSize <= total && total <= pageHeaderSize+i*pageSize
	//lean:decreases len(itemBytes) - i
	for i := 0; i < len(itemBytes); i++ {
		total += itemBytes[i]
	}

	bestMid := -1
	bestMaxBytes := pageSize + 1
	leftSize := pageHeaderSize

	//lean:invariant 1 <= mid && (len(itemBytes) == 0 || mid <= len(itemBytes))
	//lean:invariant pageHeaderSize <= leftSize && leftSize <= pageHeaderSize+(mid-1)*pageSize
	//lean:invariant bestMid == -1 || (1 <= bestMid && bestMid < len(itemBytes))
	//lean:invariant bestMid > 0 && maxKeys > 0 ==> bestMid <= maxKeys && len(itemBytes)-bestMid <= maxKeys
	//lean:decreases len(itemBytes) - mid
	for mid := 1; mid < len(itemBytes); mid++ {
		leftSize += itemBytes[mid-1]
		rightSize := pageHeaderSize + (total - leftSize)
		keysOK := maxKeys == 0 || (mid <= maxKeys && len(itemBytes)-mid <= maxKeys)
		if keysOK && leftSize <= pageSize && rightSize <= pageSize {
			m := leftSize
			if rightSize > m {
				m = rightSize
			}
			if m < bestMaxBytes {
				bestMaxBytes = m
				bestMid = mid
			}
		}
	}
	return bestMid
}

// NextGreedyChunkEnd computes the exclusive end index for the next greedy
// multi-way split chunk starting at start, guaranteeing strict progress
// (start < result <= len(itemBytes)) and respecting maxKeys when > 0.
//
//lean:requires 0 <= start && start < len(itemBytes) && len(itemBytes) <= 100000
//lean:requires pageSize >= 256 && pageSize <= 1000000000
//lean:requires maxKeys >= 0 && maxKeys <= 1000000000
//lean:requires forall i int :: 0 <= i && i < len(itemBytes) ==> 0 <= itemBytes[i] && itemBytes[i] <= pageSize
//lean:ensures start < result && result <= len(itemBytes)
//lean:ensures maxKeys > 0 ==> result-start <= maxKeys
func NextGreedyChunkEnd(itemBytes []int, start, pageSize, maxKeys int) int {
	end := start + 1
	size := pageHeaderSize + itemBytes[start]
	//lean:invariant start < end && end <= len(itemBytes)
	//lean:invariant maxKeys > 0 ==> end-start <= maxKeys
	//lean:invariant 0 <= size && size <= pageHeaderSize+(end-start)*pageSize
	//lean:decreases len(itemBytes) - end
	for end < len(itemBytes) {
		if maxKeys > 0 && end-start >= maxKeys {
			break
		}
		next := itemBytes[end]
		if size+next > pageSize {
			break
		}
		size += next
		end++
	}
	return end
}

// SplitLeafEntries performs balanced byte-aware 2-way splitting when possible,
// falling back to greedy multi-way packing when 2 pages cannot hold all entries.
func SplitLeafEntries(entries []LeafItem, pageSize, maxKeys int) [][]LeafItem {
	itemBytes := make([]int, len(entries))
	for i, e := range entries {
		itemBytes[i] = leafEntryHeaderSize + len(e.Key) + len(e.Value)
	}
	if mid := FindBestSplitMid(itemBytes, pageSize, maxKeys); mid != -1 {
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

// SplitBranchEntries performs balanced byte-aware 2-way splitting when possible,
// falling back to greedy multi-way packing when 2 pages cannot hold all entries.
func SplitBranchEntries(entries []BranchItem, pageSize, maxKeys int) [][]BranchItem {
	itemBytes := make([]int, len(entries))
	for i, e := range entries {
		itemBytes[i] = branchEntryHeaderSize + len(e.Key)
	}
	if mid := FindBestSplitMid(itemBytes, pageSize, maxKeys); mid != -1 {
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
