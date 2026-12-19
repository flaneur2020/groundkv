// Package gobra provides GroundKV's Gobra-verified pure-Go storage
// kernel (`engine/core.Core`), verified directly from Go comment annotations
// (`//@` and `/*@ ... @*/`) via ETH Zurich's Gobra (Viper/Z3).
package gobra

import (
	"github.com/flaneur2020/groundkv/engine"
	"github.com/flaneur2020/groundkv/engine/core"
	"github.com/flaneur2020/groundkv/engine/verified/gobra/impl"
)

type gobraCore struct{}

var (
	_ core.Core = gobraCore{}

	defaultGobraCore core.Core = gobraCore{}
)

// NewCore returns GroundKV's Gobra-verified native-Go core.Core.
func NewCore() core.Core { return defaultGobraCore }

// Open opens or initializes a GroundKV database backed by the Gobra-verified Core.
func Open(path string, opts *engine.Options) (*engine.DB, error) {
	return engine.Open(path, withGobraCore(opts))
}

// OpenStorage opens or initializes a GroundKV database on st backed by the Gobra-verified Core.
func OpenStorage(st engine.Storage, opts *engine.Options) (*engine.DB, error) {
	return engine.OpenStorage(st, withGobraCore(opts))
}

func withGobraCore(opts *engine.Options) *engine.Options {
	var cfg engine.Options
	if opts != nil {
		cfg = *opts
	}
	cfg.Core = defaultGobraCore
	return &cfg
}

func errFromCode(code int) error {
	switch code {
	case impl.ErrCodeOK:
		return nil
	case impl.ErrCodeCorruptedMeta:
		return core.ErrCorruptedMeta
	case impl.ErrCodeCorruptedPage:
		return core.ErrCorruptedPage
	case impl.ErrCodeValueTooLarge:
		return core.ErrValueTooLarge
	case impl.ErrCodeKeyTooLarge:
		return core.ErrKeyTooLarge
	default:
		return core.ErrCorruptedPage
	}
}

func toHeader(h core.PageHeader) impl.Header {
	return impl.Header{
		PGID:     uint64(h.PGID),
		Flags:    h.Flags,
		Count:    h.Count,
		Checksum: h.Checksum,
		TxID:     h.TxID,
	}
}

func fromHeader(h impl.Header) core.PageHeader {
	return core.PageHeader{
		PGID:     core.PageID(h.PGID),
		Flags:    h.Flags,
		Count:    h.Count,
		Checksum: h.Checksum,
		TxID:     h.TxID,
	}
}

func toMetaBlock(m core.Meta) impl.MetaBlock {
	return impl.MetaBlock{
		Magic:     m.Magic,
		Version:   m.Version,
		PageSize:  m.PageSize,
		Root:      uint64(m.Root),
		HighWater: uint64(m.HighWater),
		TxID:      m.TxID,
		Freelist:  uint64(m.Freelist),
	}
}

func fromMetaBlock(m impl.MetaBlock) core.Meta {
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

func toLeafItems(entries []core.LeafEntry) []impl.LeafItem {
	out := make([]impl.LeafItem, len(entries))
	for i, e := range entries {
		out[i] = impl.LeafItem{Key: e.Key, Value: e.Value}
	}
	return out
}

func fromLeafItems(items []impl.LeafItem) []core.LeafEntry {
	out := make([]core.LeafEntry, len(items))
	for i, e := range items {
		out[i] = core.LeafEntry{Key: e.Key, Value: e.Value}
	}
	return out
}

func toBranchItems(entries []core.BranchEntry) []impl.BranchItem {
	out := make([]impl.BranchItem, len(entries))
	for i, e := range entries {
		out[i] = impl.BranchItem{Key: e.Key, Child: uint64(e.Child)}
	}
	return out
}

func fromBranchItems(items []impl.BranchItem) []core.BranchEntry {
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

func (gobraCore) EncodePageHeader(h core.PageHeader) []byte {
	return impl.EncodePageHeader(toHeader(h))
}

func (gobraCore) DecodePageHeader(buf []byte) (core.PageHeader, error) {
	h, code := impl.DecodePageHeader(buf)
	return fromHeader(h), errFromCode(code)
}

func (gobraCore) MetaSlot(txid uint64) core.PageID {
	return core.PageID(impl.MetaSlot(txid))
}

func (gobraCore) EncodeMetaPage(pageSize int, slot core.PageID, m core.Meta) ([]byte, error) {
	if pageSize < impl.MinPageSize {
		return nil, core.ErrCorruptedMeta
	}
	return impl.EncodeMetaPage(pageSize, uint64(slot), toMetaBlock(m)), nil
}

func (gobraCore) DecodeMetaPayload(buf []byte, slot core.PageID, h core.PageHeader) (core.Meta, error) {
	m, code := impl.DecodeMetaPayload(buf, uint64(slot), toHeader(h))
	return fromMetaBlock(m), errFromCode(code)
}

func (gobraCore) LeafEncodedSize(entries []core.LeafEntry) int {
	return impl.LeafEncodedSize(toLeafItems(entries))
}

func (gobraCore) EncodeLeafPage(pageSize int, pgid core.PageID, txid uint64, entries []core.LeafEntry) ([]byte, error) {
	buf, code := impl.EncodeLeafPage(pageSize, uint64(pgid), txid, toLeafItems(entries))
	return buf, errFromCode(code)
}

func (gobraCore) DecodeLeafPage(buf []byte, h core.PageHeader) ([]core.LeafEntry, error) {
	items, code := impl.DecodeLeafPage(buf, toHeader(h))
	return fromLeafItems(items), errFromCode(code)
}

func (gobraCore) BranchEncodedSize(entries []core.BranchEntry) int {
	return impl.BranchEncodedSize(toBranchItems(entries))
}

func (gobraCore) EncodeBranchPage(pageSize int, pgid core.PageID, txid uint64, entries []core.BranchEntry) ([]byte, error) {
	buf, code := impl.EncodeBranchPage(pageSize, uint64(pgid), txid, toBranchItems(entries))
	return buf, errFromCode(code)
}

func (gobraCore) DecodeBranchPage(buf []byte, h core.PageHeader) ([]core.BranchEntry, error) {
	items, code := impl.DecodeBranchPage(buf, toHeader(h))
	return fromBranchItems(items), errFromCode(code)
}

func (gobraCore) MaxFreelistIDsPerPage(pageSize int) int {
	return impl.MaxFreelistIDsPerPage(pageSize)
}

func (gobraCore) EncodeFreelistPage(pageSize int, pgid core.PageID, txid uint64, next core.PageID, ids []core.PageID) ([]byte, error) {
	buf, code := impl.EncodeFreelistPage(pageSize, uint64(pgid), txid, uint64(next), toUint64Slice(ids))
	return buf, errFromCode(code)
}

func (gobraCore) DecodeFreelistPage(buf []byte, h core.PageHeader) (core.PageID, []core.PageID, error) {
	next, ids, code := impl.DecodeFreelistPage(buf, toHeader(h))
	return core.PageID(next), fromUint64Slice(ids), errFromCode(code)
}

// --- core.BTreeNode delegation ---

func (gobraCore) LeafGet(entries []core.LeafEntry, key []byte) ([]byte, bool) {
	return impl.LeafGet(toLeafItems(entries), key)
}

func (gobraCore) LeafPut(entries []core.LeafEntry, key, value []byte) []core.LeafEntry {
	return fromLeafItems(impl.LeafPut(toLeafItems(entries), key, value))
}

func (gobraCore) LeafDelete(entries []core.LeafEntry, key []byte) ([]core.LeafEntry, bool) {
	items, ok := impl.LeafDelete(toLeafItems(entries), key)
	if !ok {
		return entries, false
	}
	return fromLeafItems(items), true
}

func (gobraCore) BranchChildIndex(entries []core.BranchEntry, key []byte) int {
	return impl.BranchChildIndex(toBranchItems(entries), key)
}

func (gobraCore) SplitLeafEntries(entries []core.LeafEntry, pageSize, maxKeys int) [][]core.LeafEntry {
	raw := impl.SplitLeafEntries(toLeafItems(entries), pageSize, maxKeys)
	out := make([][]core.LeafEntry, len(raw))
	for i, ch := range raw {
		out[i] = fromLeafItems(ch)
	}
	return out
}

func (gobraCore) SplitBranchEntries(entries []core.BranchEntry, pageSize, maxKeys int) [][]core.BranchEntry {
	raw := impl.SplitBranchEntries(toBranchItems(entries), pageSize, maxKeys)
	out := make([][]core.BranchEntry, len(raw))
	for i, ch := range raw {
		out[i] = fromBranchItems(ch)
	}
	return out
}

// --- core.Freelist delegation ---

func (gobraCore) ReleaseBound(currentTxID uint64, hasReader bool, minActiveReaderTxID uint64) uint64 {
	return impl.ReleaseBound(currentTxID, hasReader, minActiveReaderTxID)
}

func (gobraCore) ComputeFreelistPageCount(initialAllLen, freeCount, localFreeLen, perPage int) int {
	return impl.ComputeFreelistPageCount(initialAllLen, freeCount, localFreeLen, perPage)
}

func (gobraCore) NewFreelist() core.FreelistPool {
	return newGobraFreelistPool()
}

// --- core.Protocol delegation ---

func (gobraCore) SelectRecoveredMeta(meta0 core.Meta, ok0 bool, meta1 core.Meta, ok1 bool) (core.Meta, error) {
	m, code := impl.SelectRecoveredMeta(toMetaBlock(meta0), ok0, toMetaBlock(meta1), ok1)
	return fromMetaBlock(m), errFromCode(code)
}

func (gobraCore) ValidNextPhase(current, next core.CommitPhase) bool {
	return impl.ValidNextPhase(uint8(current), uint8(next))
}
