package lean

import (
	"github.com/flaneur2020/groundkv/engine/core"
	"github.com/flaneur2020/groundkv/engine/verified/lean/impl"
)

type leanPendingBucket struct {
	txid uint64
	ids  []uint64
}

// leanFreelistPool implements core.FreelistPool using the Lean-verified
// sorted-slice primitives impl.InsertSortedPageID and impl.PopLowestPageID.
type leanFreelistPool struct {
	free    []uint64
	pending []leanPendingBucket
}

func newLeanFreelistPool() *leanFreelistPool {
	return &leanFreelistPool{}
}

func (fl *leanFreelistPool) FreeCount() int {
	return len(fl.free)
}

func (fl *leanFreelistPool) AddPending(txid uint64, ids []core.PageID) {
	if len(ids) == 0 {
		return
	}
	idx := -1
	for i, b := range fl.pending {
		if b.txid == txid {
			idx = i
			break
		}
	}
	var bucket []uint64
	if idx >= 0 {
		bucket = fl.pending[idx].ids
	}
	for _, id := range ids {
		bucket = impl.InsertSortedPageID(bucket, uint64(id))
	}
	if len(bucket) == 0 {
		return
	}
	if idx >= 0 {
		fl.pending[idx].ids = bucket
		return
	}
	pos := len(fl.pending)
	for i, b := range fl.pending {
		if txid < b.txid {
			pos = i
			break
		}
	}
	fl.pending = append(fl.pending, leanPendingBucket{})
	copy(fl.pending[pos+1:], fl.pending[pos:])
	fl.pending[pos] = leanPendingBucket{txid: txid, ids: bucket}
}

func (fl *leanFreelistPool) Release(maxSafeTxID uint64) {
	if len(fl.pending) == 0 {
		return
	}
	kept := fl.pending[:0]
	for _, b := range fl.pending {
		if b.txid <= maxSafeTxID {
			for _, id := range b.ids {
				fl.free = impl.InsertSortedPageID(fl.free, id)
			}
		} else {
			kept = append(kept, b)
		}
	}
	fl.pending = kept
}

func (fl *leanFreelistPool) Pop() (core.PageID, bool) {
	lowest, rest, ok := impl.PopLowestPageID(fl.free)
	if !ok {
		return 0, false
	}
	fl.free = rest
	return core.PageID(lowest), true
}

func (fl *leanFreelistPool) ReturnToFree(ids []core.PageID) {
	for _, id := range ids {
		fl.free = impl.InsertSortedPageID(fl.free, uint64(id))
	}
}

func (fl *leanFreelistPool) FreeIDs() []core.PageID {
	return fromLeanUint64Slice(fl.free)
}

func (fl *leanFreelistPool) PendingTxIDs() []uint64 {
	out := make([]uint64, 0, len(fl.pending))
	for _, b := range fl.pending {
		if len(b.ids) > 0 {
			out = append(out, b.txid)
		}
	}
	return out
}

func (fl *leanFreelistPool) SnapshotAllIDs(extraIDs []core.PageID) []core.PageID {
	out := make([]uint64, len(fl.free))
	copy(out, fl.free)
	for _, b := range fl.pending {
		for _, id := range b.ids {
			out = impl.InsertSortedPageID(out, id)
		}
	}
	for _, id := range extraIDs {
		out = impl.InsertSortedPageID(out, uint64(id))
	}
	return fromLeanUint64Slice(out)
}
