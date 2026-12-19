// Package leanverified provides GroundKV's Lean 4-verified pure-Go storage
// kernel (`engine/core.Core`), verified directly from Go source via go2lean.
//
// Unlike engine/verified (which compiles Dafny -> Go with a Dafny runtime),
// engine/leanverified executes native Go directly with zero runtime overhead
// while proving safety, termination, and functional specifications in Lean 4
// under engine/leanverified/internal/kernel/.
package leanverified

import (
	"github.com/flaneur2020/groundkv/engine"
	"github.com/flaneur2020/groundkv/engine/core"
	"github.com/flaneur2020/groundkv/engine/leanverified/internal/kernel"
)

type leanCore struct{}

var (
	_ core.Core = leanCore{}

	defaultLeanCore core.Core = leanCore{}
)

// NewCore returns GroundKV's Lean 4-verified native-Go core.Core.
func NewCore() core.Core { return defaultLeanCore }

// Open opens or initializes a GroundKV database backed by the Lean-verified Core.
func Open(path string, opts *engine.Options) (*engine.DB, error) {
	return engine.Open(path, withLeanCore(opts))
}

// OpenStorage opens or initializes a GroundKV database on st backed by the Lean-verified Core.
func OpenStorage(st engine.Storage, opts *engine.Options) (*engine.DB, error) {
	return engine.OpenStorage(st, withLeanCore(opts))
}

func withLeanCore(opts *engine.Options) *engine.Options {
	var cfg engine.Options
	if opts != nil {
		cfg = *opts
	}
	cfg.Core = defaultLeanCore
	return &cfg
}

func errFromCode(code int) error {
	switch code {
	case kernel.ErrCodeOK:
		return nil
	case kernel.ErrCodeCorruptedMeta:
		return core.ErrCorruptedMeta
	case kernel.ErrCodeCorruptedPage:
		return core.ErrCorruptedPage
	case kernel.ErrCodeValueTooLarge:
		return core.ErrValueTooLarge
	case kernel.ErrCodeKeyTooLarge:
		return core.ErrKeyTooLarge
	default:
		return core.ErrCorruptedPage
	}
}

func toHeader(h core.PageHeader) kernel.Header {
	return kernel.Header{
		PGID:     uint64(h.PGID),
		Flags:    h.Flags,
		Count:    h.Count,
		Checksum: h.Checksum,
		TxID:     h.TxID,
	}
}

func fromHeader(h kernel.Header) core.PageHeader {
	return core.PageHeader{
		PGID:     core.PageID(h.PGID),
		Flags:    h.Flags,
		Count:    h.Count,
		Checksum: h.Checksum,
		TxID:     h.TxID,
	}
}

func toMetaBlock(m core.Meta) kernel.MetaBlock {
	return kernel.MetaBlock{
		Magic:     m.Magic,
		Version:   m.Version,
		PageSize:  m.PageSize,
		Root:      uint64(m.Root),
		HighWater: uint64(m.HighWater),
		TxID:      m.TxID,
		Freelist:  uint64(m.Freelist),
	}
}

func fromMetaBlock(m kernel.MetaBlock) core.Meta {
	return core.Meta{
		Magic:     m.Magic,
		Version:   m.Version,
		PageSize:  m.PageSize,
		Root:      core.PageID(m.Root),
		HighWater: core.PageID(m.HighWater),
		TxID:      m.TxID,
		Freelist:  core.PageID(m.Freelist),
	}
}

func toLeafItems(entries []core.LeafEntry) []kernel.LeafItem {
	out := make([]kernel.LeafItem, len(entries))
	for i, e := range entries {
		out[i] = kernel.LeafItem{Key: e.Key, Value: e.Value}
	}
	return out
}

func fromLeafItems(items []kernel.LeafItem) []core.LeafEntry {
	out := make([]core.LeafEntry, len(items))
	for i, e := range items {
		out[i] = core.LeafEntry{Key: e.Key, Value: e.Value}
	}
	return out
}

func toBranchItems(entries []core.BranchEntry) []kernel.BranchItem {
	out := make([]kernel.BranchItem, len(entries))
	for i, e := range entries {
		out[i] = kernel.BranchItem{Key: e.Key, Child: uint64(e.Child)}
	}
	return out
}

func fromBranchItems(items []kernel.BranchItem) []core.BranchEntry {
	out := make([]core.BranchEntry, len(items))
	for i, e := range items {
		out[i] = core.BranchEntry{Key: e.Key, Child: core.PageID(e.Child)}
	}
	return out
}

func toUint64Slice(ids []core.PageID) []uint64 {
	out := make([]uint64, len(ids))
	for i, id := range ids {
		out[i] = uint64(id)
	}
	return out
}

func fromUint64Slice(ids []uint64) []core.PageID {
	out := make([]core.PageID, len(ids))
	for i, id := range ids {
		out[i] = core.PageID(id)
	}
	return out
}

// --- core.Codec delegation ---

func (leanCore) EncodePageHeader(h core.PageHeader) []byte {
	return kernel.EncodePageHeader(toHeader(h))
}

func (leanCore) DecodePageHeader(buf []byte) (core.PageHeader, error) {
	h, code := kernel.DecodePageHeader(buf)
	return fromHeader(h), errFromCode(code)
}

func (leanCore) MetaSlot(txid uint64) core.PageID {
	return core.PageID(kernel.MetaSlot(txid))
}

func (leanCore) EncodeMetaPage(pageSize int, slot core.PageID, m core.Meta) ([]byte, error) {
	buf, code := kernel.EncodeMetaPage(pageSize, uint64(slot), toMetaBlock(m))
	return buf, errFromCode(code)
}

func (leanCore) DecodeMetaPayload(buf []byte, slot core.PageID, h core.PageHeader) (core.Meta, error) {
	m, code := kernel.DecodeMetaPayload(buf, uint64(slot), toHeader(h))
	return fromMetaBlock(m), errFromCode(code)
}

func (leanCore) LeafEncodedSize(entries []core.LeafEntry) int {
	return kernel.LeafEncodedSize(toLeafItems(entries))
}

func (leanCore) EncodeLeafPage(pageSize int, pgid core.PageID, txid uint64, entries []core.LeafEntry) ([]byte, error) {
	buf, code := kernel.EncodeLeafPage(pageSize, uint64(pgid), txid, toLeafItems(entries))
	return buf, errFromCode(code)
}

func (leanCore) DecodeLeafPage(buf []byte, h core.PageHeader) ([]core.LeafEntry, error) {
	items, code := kernel.DecodeLeafPage(buf, toHeader(h))
	return fromLeafItems(items), errFromCode(code)
}

func (leanCore) BranchEncodedSize(entries []core.BranchEntry) int {
	return kernel.BranchEncodedSize(toBranchItems(entries))
}

func (leanCore) EncodeBranchPage(pageSize int, pgid core.PageID, txid uint64, entries []core.BranchEntry) ([]byte, error) {
	buf, code := kernel.EncodeBranchPage(pageSize, uint64(pgid), txid, toBranchItems(entries))
	return buf, errFromCode(code)
}

func (leanCore) DecodeBranchPage(buf []byte, h core.PageHeader) ([]core.BranchEntry, error) {
	items, code := kernel.DecodeBranchPage(buf, toHeader(h))
	return fromBranchItems(items), errFromCode(code)
}

func (leanCore) MaxFreelistIDsPerPage(pageSize int) int {
	return kernel.MaxFreelistIDsPerPage(pageSize)
}

func (leanCore) EncodeFreelistPage(pageSize int, pgid core.PageID, txid uint64, next core.PageID, ids []core.PageID) ([]byte, error) {
	buf, code := kernel.EncodeFreelistPage(pageSize, uint64(pgid), txid, uint64(next), toUint64Slice(ids))
	return buf, errFromCode(code)
}

func (leanCore) DecodeFreelistPage(buf []byte, h core.PageHeader) (core.PageID, []core.PageID, error) {
	next, ids, code := kernel.DecodeFreelistPage(buf, toHeader(h))
	return core.PageID(next), fromUint64Slice(ids), errFromCode(code)
}

// --- core.BTreeNode delegation ---

func (leanCore) LeafGet(entries []core.LeafEntry, key []byte) ([]byte, bool) {
	return kernel.LeafGet(toLeafItems(entries), key)
}

func (leanCore) LeafPut(entries []core.LeafEntry, key, value []byte) []core.LeafEntry {
	return fromLeafItems(kernel.LeafPut(toLeafItems(entries), key, value))
}

func (leanCore) LeafDelete(entries []core.LeafEntry, key []byte) ([]core.LeafEntry, bool) {
	items, ok := kernel.LeafDelete(toLeafItems(entries), key)
	if !ok {
		return entries, false
	}
	return fromLeafItems(items), true
}

func (leanCore) BranchChildIndex(entries []core.BranchEntry, key []byte) int {
	return kernel.BranchChildIndex(toBranchItems(entries), key)
}

func (leanCore) SplitLeafEntries(entries []core.LeafEntry, pageSize, maxKeys int) [][]core.LeafEntry {
	raw := kernel.SplitLeafEntries(toLeafItems(entries), pageSize, maxKeys)
	out := make([][]core.LeafEntry, len(raw))
	for i, ch := range raw {
		out[i] = fromLeafItems(ch)
	}
	return out
}

func (leanCore) SplitBranchEntries(entries []core.BranchEntry, pageSize, maxKeys int) [][]core.BranchEntry {
	raw := kernel.SplitBranchEntries(toBranchItems(entries), pageSize, maxKeys)
	out := make([][]core.BranchEntry, len(raw))
	for i, ch := range raw {
		out[i] = fromBranchItems(ch)
	}
	return out
}

// --- core.Freelist delegation ---

func (leanCore) ReleaseBound(currentTxID uint64, hasReader bool, minActiveReaderTxID uint64) uint64 {
	return kernel.ReleaseBound(currentTxID, hasReader, minActiveReaderTxID)
}

func (leanCore) ComputeFreelistPageCount(initialAllLen, freeCount, localFreeLen, perPage int) int {
	return kernel.ComputeFreelistPageCount(initialAllLen, freeCount, localFreeLen, perPage)
}

func (leanCore) NewFreelist() core.FreelistPool {
	return newLeanFreelistPool()
}

// --- core.Protocol delegation ---

func (leanCore) SelectRecoveredMeta(meta0 core.Meta, ok0 bool, meta1 core.Meta, ok1 bool) (core.Meta, error) {
	m, code := kernel.SelectRecoveredMeta(toMetaBlock(meta0), ok0, toMetaBlock(meta1), ok1)
	return fromMetaBlock(m), errFromCode(code)
}

func (leanCore) ValidNextPhase(current, next core.CommitPhase) bool {
	return kernel.ValidNextPhase(uint8(current), uint8(next))
}
