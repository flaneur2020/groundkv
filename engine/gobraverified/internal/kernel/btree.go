package kernel

/*@
ghost
decreases len(a) + len(b)
pure func cmpBytes(a, b seq[byte]) (res int) {
	return len(a) == 0 && len(b) == 0 ? 0 :
		(len(a) == 0 ? -1 :
		(len(b) == 0 ? 1 :
		(a[0] < b[0] ? -1 :
		(a[0] > b[0] ? 1 :
		cmpBytes(a[1:], b[1:])))))
}

ghost
requires 0 <= from && from <= len(s)
requires forall i int :: from <= i && i < len(s) ==> acc(&s[i], 1/64)
decreases len(s) - from
pure func sliceToSeq(s []byte, from int) seq[byte] {
	return from == len(s) ? seq[byte]{} : seq[byte]{s[from]} ++ sliceToSeq(s, from+1)
}

ghost
requires 0 <= i && i <= len(a) && i <= len(b)
requires forall k int :: 0 <= k && k < i ==> a[k] == b[k]
ensures cmpBytes(a, b) == cmpBytes(a[i:], b[i:])
decreases i
func cmpBytesDropPrefix(a, b seq[byte], i int) {
	if i == 0 {
		assert a[0:] == a
		assert b[0:] == b
	} else {
		cmpBytesDropPrefix(a[1:], b[1:], i-1)
		assert a[1:][i-1:] == a[i:]
		assert b[1:][i-1:] == b[i:]
	}
}

ghost
requires 0 <= from && from <= len(s)
preserves forall k int :: 0 <= k && k < len(s) ==> acc(&s[k], 1/32)
ensures len(sliceToSeq(s, from)) == len(s) - from
ensures forall k int :: 0 <= k && k < len(s) - from ==> sliceToSeq(s, from)[k] == s[from+k]
decreases len(s) - from
func sliceToSeqProps(s []byte, from int) {
	if from < len(s) {
		sliceToSeqProps(s, from+1)
	}
}

ghost
requires cmpBytes(a, b) < 0 && cmpBytes(b, c) < 0
ensures cmpBytes(a, c) < 0
decreases len(a) + len(b) + len(c)
func cmpBytesTrans(a, b, c seq[byte]) {
	if len(a) > 0 && len(b) > 0 && len(c) > 0 {
		if a[0] == b[0] && b[0] == c[0] {
			cmpBytesTrans(a[1:], b[1:], c[1:])
		}
	}
}

ghost
ensures (cmpBytes(a, b) == 0) == (a == b)
decreases len(a) + len(b)
func cmpBytesEq(a, b seq[byte]) {
	if len(a) > 0 && len(b) > 0 && a[0] == b[0] {
		cmpBytesEq(a[1:], b[1:])
		if a[1:] == b[1:] {
			assert a == seq[byte]{a[0]} ++ a[1:]
			assert b == seq[byte]{b[0]} ++ b[1:]
		}
	}
}

ghost
requires cmpBytes(a, b) < 0 && cmpBytes(b, c) <= 0
ensures cmpBytes(a, c) < 0
decreases
func cmpBytesLtLeTrans(a, b, c seq[byte]) {
	if cmpBytes(b, c) < 0 {
		cmpBytesTrans(a, b, c)
	} else {
		cmpBytesEq(b, c)
	}
}

ghost
requires cmpBytes(a, b) < 0 && cmpBytes(a, c) >= 0
ensures cmpBytes(b, c) >= 0
decreases
func cmpBytesLtGeTrans(a, b, c seq[byte]) {
	if cmpBytes(b, c) < 0 {
		cmpBytesTrans(a, b, c)
	}
}

ghost
requires cmpBytes(a, b) < 0 && cmpBytes(a, c) > 0
ensures cmpBytes(b, c) > 0
decreases
func cmpBytesLtGtTrans(a, b, c seq[byte]) {
	if cmpBytes(b, c) <= 0 {
		cmpBytesLtLeTrans(a, b, c)
	}
}
@*/

// CompareBytes compares two byte slices lexicographically, returning -1, 0, or +1.
//
//@ preserves forall i int :: 0 <= i && i < len(a) ==> acc(&a[i], 1/16)
//@ preserves forall i int :: 0 <= i && i < len(b) ==> acc(&b[i], 1/16)
//@ ensures -1 <= res && res <= 1
//@ ensures res == cmpBytes(sliceToSeq(a, 0), sliceToSeq(b, 0))
//@ decreases
func CompareBytes(a, b []byte) (res int) {
	//@ sliceToSeqProps(a, 0)
	//@ sliceToSeqProps(b, 0)
	//@ ghost sa := sliceToSeq(a, 0)
	//@ ghost sb := sliceToSeq(b, 0)
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	//@ invariant 0 <= i && i <= n
	//@ invariant forall k int :: 0 <= k && k < len(a) ==> acc(&a[k], 1/32)
	//@ invariant forall k int :: 0 <= k && k < len(b) ==> acc(&b[k], 1/32)
	//@ invariant sa == sliceToSeq(a, 0) && sb == sliceToSeq(b, 0)
	//@ invariant len(sa) == len(a) && len(sb) == len(b)
	//@ invariant forall k int :: 0 <= k && k < len(a) ==> sa[k] == a[k]
	//@ invariant forall k int :: 0 <= k && k < len(b) ==> sb[k] == b[k]
	//@ invariant forall k int :: 0 <= k && k < i ==> sa[k] == sb[k]
	//@ decreases n - i
	for i := 0; i < n; i++ {
		if a[i] < b[i] {
			//@ cmpBytesDropPrefix(sa, sb, i)
			return -1
		}
		if a[i] > b[i] {
			//@ cmpBytesDropPrefix(sa, sb, i)
			return 1
		}
	}
	//@ cmpBytesDropPrefix(sa, sb, n)
	if len(a) < len(b) {
		return -1
	}
	if len(a) > len(b) {
		return 1
	}
	return 0
}

/*@
pred byteSliceVal(s []byte, v seq[byte]) {
	(forall j int :: 0 <= j && j < len(s) ==> acc(&s[j], 1/2)) &&
	v == sliceToSeq(s, 0)
}
@*/

// LeafFindIndex performs binary search on strictly sorted leaf entries and
// returns the smallest index i in [0, len(entries)] with entries[i].Key >= key.
//
//@ requires len(keys) == len(entries)
//@ preserves forall i int :: 0 <= i && i < len(entries) ==> acc(&entries[i], 1/2)
//@ preserves forall i int :: 0 <= i && i < len(entries) ==> acc(byteSliceVal(entries[i].Key, keys[i]), 1/2)
//@ preserves forall j int :: 0 <= j && j < len(key) ==> acc(&key[j], 1/2)
//@ requires forall i, j int :: 0 <= i && i < j && j < len(keys) ==> cmpBytes(keys[i], keys[j]) < 0
//@ ensures 0 <= idx && idx <= len(entries)
//@ ensures forall i int :: 0 <= i && i < idx ==> cmpBytes(keys[i], sliceToSeq(key, 0)) < 0
//@ ensures forall i int :: idx <= i && i < len(entries) ==> cmpBytes(keys[i], sliceToSeq(key, 0)) >= 0
//@ decreases
func LeafFindIndex(entries []LeafItem, key []byte /*@, ghost keys seq[seq[byte]] @*/) (idx int) {
	//@ ghost kseq := sliceToSeq(key, 0)
	lo := 0
	hi := len(entries)
	//@ invariant 0 <= lo && lo <= hi && hi <= len(entries)
	//@ invariant forall i int :: 0 <= i && i < len(entries) ==> acc(&entries[i], 1/4)
	//@ invariant forall i int :: 0 <= i && i < len(entries) ==> acc(byteSliceVal(entries[i].Key, keys[i]), 1/4)
	//@ invariant forall j int :: 0 <= j && j < len(key) ==> acc(&key[j], 1/4)
	//@ invariant kseq == sliceToSeq(key, 0)
	//@ invariant forall i int :: 0 <= i && i < lo ==> cmpBytes(keys[i], kseq) < 0
	//@ invariant forall i int :: hi <= i && i < len(entries) ==> cmpBytes(keys[i], kseq) >= 0
	//@ decreases hi - lo
	for lo < hi {
		mid := lo + (hi-lo)/2
		//@ unfold acc(byteSliceVal(entries[mid].Key, keys[mid]), 1/4)
		cmp := CompareBytes(entries[mid].Key, key)
		//@ fold acc(byteSliceVal(entries[mid].Key, keys[mid]), 1/4)
		if cmp < 0 {
			/*@
			invariant 0 <= k && k <= mid + 1
			invariant forall i int :: 0 <= i && i < k ==> cmpBytes(keys[i], kseq) < 0
			decreases mid + 1 - k
			for k := 0; k < mid+1; k++ {
				if k < mid {
					cmpBytesTrans(keys[k], keys[mid], kseq)
				}
			}
			@*/
			lo = mid + 1
		} else {
			/*@
			invariant mid <= k && k <= len(entries)
			invariant forall i int :: mid <= i && i < k ==> cmpBytes(keys[i], kseq) >= 0
			decreases len(entries) - k
			for k := mid; k < len(entries); k++ {
				if mid < k {
					cmpBytesLtGeTrans(keys[mid], keys[k], kseq)
				}
			}
			@*/
			hi = mid
		}
	}
	return lo
}

// BranchChildIndex returns the child index i in [0, len(entries)-1] for routing
// key through a branch node (matching BoltDB semantics: largest i with
// entries[i].Key <= key, or 0 if key < entries[0].Key).
//
//@ requires len(entries) > 0 && len(keys) == len(entries)
//@ preserves forall i int :: 0 <= i && i < len(entries) ==> acc(&entries[i], 1/2)
//@ preserves forall i int :: 0 <= i && i < len(entries) ==> acc(byteSliceVal(entries[i].Key, keys[i]), 1/2)
//@ preserves forall j int :: 0 <= j && j < len(key) ==> acc(&key[j], 1/2)
//@ requires forall i, j int :: 0 <= i && i < j && j < len(keys) ==> cmpBytes(keys[i], keys[j]) < 0
//@ ensures 0 <= idx && idx < len(entries)
//@ ensures idx > 0 ==> cmpBytes(keys[idx], sliceToSeq(key, 0)) <= 0
//@ ensures idx + 1 < len(entries) ==> cmpBytes(keys[idx+1], sliceToSeq(key, 0)) > 0
//@ decreases
func BranchChildIndex(entries []BranchItem, key []byte /*@, ghost keys seq[seq[byte]] @*/) (idx int) {
	//@ ghost kseq := sliceToSeq(key, 0)
	lo := 0
	hi := len(entries)
	//@ invariant 0 <= lo && lo <= hi && hi <= len(entries)
	//@ invariant forall i int :: 0 <= i && i < len(entries) ==> acc(&entries[i], 1/4)
	//@ invariant forall i int :: 0 <= i && i < len(entries) ==> acc(byteSliceVal(entries[i].Key, keys[i]), 1/4)
	//@ invariant forall j int :: 0 <= j && j < len(key) ==> acc(&key[j], 1/4)
	//@ invariant kseq == sliceToSeq(key, 0)
	//@ invariant forall i int :: 0 <= i && i < lo ==> cmpBytes(keys[i], kseq) <= 0
	//@ invariant forall i int :: hi <= i && i < len(entries) ==> cmpBytes(keys[i], kseq) > 0
	//@ decreases hi - lo
	for lo < hi {
		mid := lo + (hi-lo)/2
		//@ unfold acc(byteSliceVal(entries[mid].Key, keys[mid]), 1/4)
		cmp := CompareBytes(entries[mid].Key, key)
		//@ fold acc(byteSliceVal(entries[mid].Key, keys[mid]), 1/4)
		if cmp <= 0 {
			/*@
			invariant 0 <= k && k <= mid + 1
			invariant forall i int :: 0 <= i && i < k ==> cmpBytes(keys[i], kseq) <= 0
			decreases mid + 1 - k
			for k := 0; k < mid+1; k++ {
				if k < mid {
					cmpBytesLtLeTrans(keys[k], keys[mid], kseq)
				}
			}
			@*/
			lo = mid + 1
		} else {
			/*@
			invariant mid <= k && k <= len(entries)
			invariant forall i int :: mid <= i && i < k ==> cmpBytes(keys[i], kseq) > 0
			decreases len(entries) - k
			for k := mid; k < len(entries); k++ {
				if mid < k {
					cmpBytesLtGtTrans(keys[mid], keys[k], kseq)
				}
			}
			@*/
			hi = mid
		}
	}
	if lo == 0 {
		return 0
	}
	return lo - 1
}

// FindBestSplitMid finds the most balanced 2-way split index mid in [1, len(itemBytes)-1]
// where both halves fit within pageSize (including PageHeaderSize) and optional
// maxKeys (> 0), or returns -1 if no 2-way split fits.
//
//@ preserves forall i int :: 0 <= i && i < len(itemBytes) ==> acc(&itemBytes[i], 1/2)
//@ requires pageSize >= MinPageSize && pageSize <= 1000000000
//@ requires maxKeys >= 0 && maxKeys <= 1000000000
//@ requires len(itemBytes) <= 100000
//@ requires forall i int :: 0 <= i && i < len(itemBytes) ==> 0 <= itemBytes[i] && itemBytes[i] <= pageSize
//@ ensures bestMid == -1 || (1 <= bestMid && bestMid < len(itemBytes))
//@ ensures bestMid > 0 && maxKeys > 0 ==> bestMid <= maxKeys && len(itemBytes) - bestMid <= maxKeys
//@ decreases
func FindBestSplitMid(itemBytes []int, pageSize, maxKeys int) (bestMid int) {
	total := PageHeaderSize
	//@ invariant 0 <= i && i <= len(itemBytes)
	//@ invariant forall k int :: 0 <= k && k < len(itemBytes) ==> acc(&itemBytes[k], 1/4)
	//@ invariant forall k int :: 0 <= k && k < len(itemBytes) ==> 0 <= itemBytes[k] && itemBytes[k] <= pageSize
	//@ invariant PageHeaderSize <= total && total <= PageHeaderSize + i * pageSize
	//@ decreases len(itemBytes) - i
	for i := 0; i < len(itemBytes); i++ {
		total += itemBytes[i]
	}

	bestMid = -1
	bestMaxBytes := pageSize + 1
	leftSize := PageHeaderSize

	//@ invariant 1 <= mid && (len(itemBytes) == 0 || mid <= len(itemBytes))
	//@ invariant forall k int :: 0 <= k && k < len(itemBytes) ==> acc(&itemBytes[k], 1/4)
	//@ invariant forall k int :: 0 <= k && k < len(itemBytes) ==> 0 <= itemBytes[k] && itemBytes[k] <= pageSize
	//@ invariant PageHeaderSize <= leftSize && leftSize <= PageHeaderSize + (mid - 1) * pageSize
	//@ invariant bestMid == -1 || (1 <= bestMid && bestMid < len(itemBytes))
	//@ invariant bestMid > 0 && maxKeys > 0 ==> bestMid <= maxKeys && len(itemBytes) - bestMid <= maxKeys
	//@ decreases len(itemBytes) - mid
	for mid := 1; mid < len(itemBytes); mid++ {
		leftSize += itemBytes[mid-1]
		rightSize := PageHeaderSize + (total - leftSize)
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
// (start < end <= len(itemBytes)) and respecting maxKeys when > 0.
//
//@ preserves forall i int :: 0 <= i && i < len(itemBytes) ==> acc(&itemBytes[i], 1/2)
//@ requires 0 <= start && start < len(itemBytes) && len(itemBytes) <= 100000
//@ requires pageSize >= MinPageSize && pageSize <= 1000000000
//@ requires maxKeys >= 0 && maxKeys <= 1000000000
//@ requires forall i int :: 0 <= i && i < len(itemBytes) ==> 0 <= itemBytes[i] && itemBytes[i] <= pageSize
//@ ensures start < end && end <= len(itemBytes)
//@ ensures maxKeys > 0 ==> end - start <= maxKeys
//@ decreases
func NextGreedyChunkEnd(itemBytes []int, start, pageSize, maxKeys int) (end int) {
	end = start + 1
	size := PageHeaderSize + itemBytes[start]
	//@ invariant start < end && end <= len(itemBytes)
	//@ invariant forall k int :: 0 <= k && k < len(itemBytes) ==> acc(&itemBytes[k], 1/4)
	//@ invariant forall k int :: 0 <= k && k < len(itemBytes) ==> 0 <= itemBytes[k] && itemBytes[k] <= pageSize
	//@ invariant maxKeys > 0 ==> end - start <= maxKeys
	//@ invariant 0 <= size && size <= PageHeaderSize + (end - start) * pageSize
	//@ decreases len(itemBytes) - end
	for end < len(itemBytes) {
		if maxKeys > 0 && end-start >= maxKeys {
			break
		}
		if size+itemBytes[end] > pageSize {
			break
		}
		size += itemBytes[end]
		end++
	}
	return end
}
