package kernel

// ReleaseBound computes the maximum transaction ID whose pending freed pages
// can safely be released back to the reusable free pool without violating
// dual-meta crash safety (currentTxID - 1) or active MVCC reader snapshots.
//
//@ requires currentTxID >= 0
//@ requires !hasReader || (minActiveReaderTxID >= 0 && minActiveReaderTxID <= currentTxID)
//@ ensures res >= 0 && res <= currentTxID
//@ ensures currentTxID > 0 ==> res <= currentTxID - 1
//@ ensures currentTxID == 0 ==> res == 0
//@ ensures hasReader ==> res <= minActiveReaderTxID
//@ decreases
func ReleaseBound(currentTxID uint64, hasReader bool, minActiveReaderTxID uint64) (res uint64) {
	var bound uint64
	if currentTxID > 0 {
		bound = currentTxID - 1
	}
	if hasReader && minActiveReaderTxID < bound {
		bound = minActiveReaderTxID
	}
	return bound
}

// ComputeFreelistPageCount computes the exact minimal number of freelist pages k >= 1
// sufficient to store all persisted free/pending page IDs under both the dual-meta
// reclamation bound (initialAllLen + localFreeLen <= k*(perPage+1)) and the
// non-reclaimed bound (initialAllLen - freeCount <= k*perPage).
//
//@ requires initialAllLen >= 0 && freeCount >= 0 && localFreeLen >= 0
//@ requires freeCount <= initialAllLen
//@ requires perPage >= 3
//@ requires initialAllLen <= 1000000000 && localFreeLen <= 1000000000 && perPage <= 1000000000
//@ ensures k >= 1
//@ ensures initialAllLen + localFreeLen <= k * (perPage + 1)
//@ ensures initialAllLen - freeCount <= k * perPage
//@ ensures k == 1 || (initialAllLen + localFreeLen > (k - 1) * (perPage + 1) || initialAllLen - freeCount > (k - 1) * perPage)
//@ decreases
func ComputeFreelistPageCount(initialAllLen, freeCount, localFreeLen, perPage int) (k int) {
	k1 := (initialAllLen + localFreeLen + perPage) / (perPage + 1)
	k2 := 0
	rem := initialAllLen - freeCount
	if rem > 0 {
		k2 = (rem + perPage - 1) / perPage
	}
	k = k1
	if k2 > k {
		k = k2
	}
	if k < 1 {
		k = 1
	}
	return k
}

// InsertSortedPageID inserts page ID id into a strictly sorted slice of valid
// page IDs (>= 2), ignoring invalid IDs (< 2) and deduplicating existing IDs.
//
//@ preserves forall i int :: 0 <= i && i < len(sorted) ==> acc(&sorted[i], 1/2)
//@ requires len(sorted) <= 1000000
//@ requires forall i, j int :: 0 <= i && i < j && j < len(sorted) ==> sorted[i] < sorted[j]
//@ requires forall i int :: 0 <= i && i < len(sorted) ==> sorted[i] >= 2
//@ ensures forall i int :: 0 <= i && i < len(out) ==> acc(&out[i])
//@ ensures id < 2 ==> len(out) == len(sorted)
//@ ensures id >= 2 ==> len(out) <= len(sorted) + 1
//@ ensures forall i, j int :: 0 <= i && i < j && j < len(out) ==> out[i] < out[j]
//@ ensures forall i int :: 0 <= i && i < len(out) ==> out[i] >= 2
//@ ensures id >= 2 ==> exists i int :: 0 <= i && i < len(out) && out[i] == id
//@ decreases
func InsertSortedPageID(sorted []uint64, id uint64) (out []uint64) {
	if id < 2 {
		out = make([]uint64, len(sorted))
		//@ invariant 0 <= i && i <= len(sorted)
		//@ invariant len(out) == len(sorted)
		//@ invariant forall k int :: 0 <= k && k < len(sorted) ==> acc(&sorted[k], 1/4)
		//@ invariant forall k int :: 0 <= k && k < len(out) ==> acc(&out[k])
		//@ invariant forall k int :: 0 <= k && k < i ==> out[k] == sorted[k]
		//@ decreases len(sorted) - i
		for i := 0; i < len(sorted); i++ {
			out[i] = sorted[i]
		}
		return out
	}

	buf := make([]uint64, len(sorted)+1)
	pos := 0
	inserted := false
	//@ invariant 0 <= i && i <= len(sorted)
	//@ invariant len(buf) == len(sorted) + 1
	//@ invariant forall k int :: 0 <= k && k < len(sorted) ==> acc(&sorted[k], 1/4)
	//@ invariant forall a, b int :: 0 <= a && a < b && b < len(sorted) ==> sorted[a] < sorted[b]
	//@ invariant forall a int :: 0 <= a && a < len(sorted) ==> sorted[a] >= 2
	//@ invariant forall k int :: 0 <= k && k < len(buf) ==> acc(&buf[k])
	//@ invariant !inserted ==> pos == i
	//@ invariant inserted ==> 0 <= pos && pos <= i + 1
	//@ invariant forall a, b int :: 0 <= a && a < b && b < pos ==> buf[a] < buf[b]
	//@ invariant forall a int :: 0 <= a && a < pos ==> buf[a] >= 2
	//@ invariant !inserted ==> forall a int :: 0 <= a && a < pos ==> buf[a] < id
	//@ invariant inserted ==> exists a int :: 0 <= a && a < pos && buf[a] == id
	//@ invariant i < len(sorted) ==> forall a int :: 0 <= a && a < pos ==> buf[a] < sorted[i]
	//@ decreases len(sorted) - i
	for i := 0; i < len(sorted); i++ {
		v := sorted[i]
		//@ assert i+1 < len(sorted) ==> v < sorted[i+1]
		if !inserted && id < v {
			buf[pos] = id
			pos++
			buf[pos] = v
			pos++
			inserted = true
		} else if !inserted && id == v {
			buf[pos] = v
			pos++
			inserted = true
		} else {
			buf[pos] = v
			pos++
		}
	}
	if !inserted {
		buf[pos] = id
		pos++
	}
	return buf[:pos]
}

// PopLowestPageID pops the minimum (first) page ID from a strictly sorted slice
// of valid page IDs (>= 2), returning the remaining strictly sorted tail.
//
//@ preserves forall i int :: 0 <= i && i < len(sorted) ==> acc(&sorted[i], 1/2)
//@ requires len(sorted) <= 1000000
//@ requires forall i, j int :: 0 <= i && i < j && j < len(sorted) ==> sorted[i] < sorted[j]
//@ requires forall i int :: 0 <= i && i < len(sorted) ==> sorted[i] >= 2
//@ ensures forall i int :: 0 <= i && i < len(rest) ==> acc(&rest[i])
//@ ensures (!ok) == (len(sorted) == 0)
//@ ensures ok ==> first == sorted[0] && first >= 2
//@ ensures ok ==> len(rest) == len(sorted) - 1
//@ ensures forall i, j int :: 0 <= i && i < j && j < len(rest) ==> rest[i] < rest[j]
//@ ensures forall i int :: 0 <= i && i < len(rest) ==> rest[i] >= 2
//@ ensures ok ==> forall i int :: 0 <= i && i < len(rest) ==> first < rest[i]
//@ decreases
func PopLowestPageID(sorted []uint64) (first uint64, rest []uint64, ok bool) {
	if len(sorted) == 0 {
		return 0, nil, false
	}
	first = sorted[0]
	rest = make([]uint64, len(sorted)-1)
	//@ invariant 1 <= i && i <= len(sorted)
	//@ invariant len(rest) == len(sorted) - 1
	//@ invariant forall k int :: 0 <= k && k < len(sorted) ==> acc(&sorted[k], 1/4)
	//@ invariant forall k int :: 0 <= k && k < len(rest) ==> acc(&rest[k])
	//@ invariant forall k int :: 0 <= k && k < i - 1 ==> rest[k] == sorted[k+1]
	//@ decreases len(sorted) - i
	for i := 1; i < len(sorted); i++ {
		rest[i-1] = sorted[i]
	}
	return first, rest, true
}
