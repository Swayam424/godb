package storage

import (
	"bytes"
	"encoding/binary"
)

const MaxLeafEntries = 4

type BTree struct {
	pager    *Pager
	rootPage uint32
}

func NewBTree(pager *Pager) *BTree {
	root := pager.Allocate()
	pager.WritePage(root, SerializeLeaf(nil, nil))
	return &BTree{pager: pager, rootPage: root}
}

// Internal node layout: byte0=type, bytes1-4=numKeys,
// then numKeys+1 child page numbers (uint32), then numKeys keys (length-prefixed)
func SerializeInternal(children []uint32, keys [][]byte) []byte {
	buf := make([]byte, PageSize)
	buf[0] = NodeInternal
	binary.LittleEndian.PutUint32(buf[1:5], uint32(len(keys)))
	offset := 5
	for _, c := range children {
		binary.LittleEndian.PutUint32(buf[offset:], c)
		offset += 4
	}
	for _, k := range keys {
		binary.LittleEndian.PutUint16(buf[offset:], uint16(len(k)))
		offset += 2
		copy(buf[offset:], k)
		offset += len(k)
	}
	return buf
}

func DeserializeInternal(data []byte) (children []uint32, keys [][]byte) {
	numKeys := binary.LittleEndian.Uint32(data[1:5])
	offset := 5
	for i := uint32(0); i < numKeys+1; i++ {
		children = append(children, binary.LittleEndian.Uint32(data[offset:]))
		offset += 4
	}
	for i := uint32(0); i < numKeys; i++ {
		kLen := binary.LittleEndian.Uint16(data[offset:])
		offset += 2
		k := make([]byte, kLen)
		copy(k, data[offset:offset+int(kLen)])
		offset += int(kLen)
		keys = append(keys, k)
	}
	return
}

// Insert walks down to the correct leaf, inserts, and splits on overflow.
// Returns (promotedKey, newRightPage, didSplit) up the recursion.
func (t *BTree) Insert(key, value []byte) error {
	promoKey, newPage, split, err := t.insert(t.rootPage, key, value)
	if err != nil {
		return err
	}
	if split {
		// old root overflowed -> make a new root
		newRoot := t.pager.Allocate()
		data := SerializeInternal([]uint32{t.rootPage, newPage}, [][]byte{promoKey})
		if err := t.pager.WritePage(newRoot, data); err != nil {
			return err
		}
		t.rootPage = newRoot
	}
	return nil
}

func (t *BTree) insert(pageNum uint32, key, value []byte) (promoKey []byte, newPage uint32, split bool, err error) {
	data, err := t.pager.ReadPage(pageNum)
	if err != nil {
		return nil, 0, false, err
	}

	if data[0] == NodeLeaf {
		keys, values := DeserializeLeaf(data)
		pos := 0
		for pos < len(keys) && bytes.Compare(keys[pos], key) < 0 {
			pos++
		}
		if pos < len(keys) && bytes.Equal(keys[pos], key) {
			values[pos] = value
		} else {
			keys = append(keys, nil)
			copy(keys[pos+1:], keys[pos:])
			keys[pos] = key
			values = append(values, nil)
			copy(values[pos+1:], values[pos:])
			values[pos] = value
		}

		if len(keys) <= MaxLeafEntries {
			t.pager.WritePage(pageNum, SerializeLeaf(keys, values))
			return nil, 0, false, nil
		}

		// split leaf
		mid := len(keys) / 2
		leftKeys, rightKeys := keys[:mid], keys[mid:]
		leftVals, rightVals := values[:mid], values[mid:]

		t.pager.WritePage(pageNum, SerializeLeaf(leftKeys, leftVals))
		rightPage := t.pager.Allocate()
		t.pager.WritePage(rightPage, SerializeLeaf(rightKeys, rightVals))

		return rightKeys[0], rightPage, true, nil
	}

	// internal node: find child to descend into
	children, keys := DeserializeInternal(data)
	childIdx := 0
	for childIdx < len(keys) && bytes.Compare(keys[childIdx], key) <= 0 {
		childIdx++
	}

	pKey, nPage, didSplit, err := t.insert(children[childIdx], key, value)
	if err != nil || !didSplit {
		return nil, 0, false, err
	}

	// insert promoted key/child into this internal node
	keys = append(keys, nil)
	copy(keys[childIdx+1:], keys[childIdx:])
	keys[childIdx] = pKey

	children = append(children, 0)
	copy(children[childIdx+2:], children[childIdx+1:])
	children[childIdx+1] = nPage

	if len(keys) <= MaxLeafEntries {
		t.pager.WritePage(pageNum, SerializeInternal(children, keys))
		return nil, 0, false, nil
	}

	// split internal node
	mid := len(keys) / 2
	promo := keys[mid]
	leftKeys, rightKeys := keys[:mid], keys[mid+1:]
	leftChildren, rightChildren := children[:mid+1], children[mid+1:]

	t.pager.WritePage(pageNum, SerializeInternal(leftChildren, leftKeys))
	rightPage := t.pager.Allocate()
	t.pager.WritePage(rightPage, SerializeInternal(rightChildren, rightKeys))

	return promo, rightPage, true, nil
}

func (t *BTree) Get(key []byte) ([]byte, bool) {
	pageNum := t.rootPage
	for {
		data, err := t.pager.ReadPage(pageNum)
		if err != nil {
			return nil, false
		}
		if data[0] == NodeLeaf {
			keys, values := DeserializeLeaf(data)
			for i, k := range keys {
				if bytes.Equal(k, key) {
					return values[i], true
				}
			}
			return nil, false
		}
		children, keys := DeserializeInternal(data)
		idx := 0
		for idx < len(keys) && bytes.Compare(keys[idx], key) <= 0 {
			idx++
		}
		pageNum = children[idx]
	}
}
func (t *BTree) Delete(key []byte) error {
	return t.delete(t.rootPage, key)
}

func (t *BTree) delete(pageNum uint32, key []byte) error {
	data, err := t.pager.ReadPage(pageNum)
	if err != nil {
		return err
	}

	if data[0] == NodeLeaf {
		keys, values := DeserializeLeaf(data)
		for i, k := range keys {
			if bytes.Equal(k, key) {
				keys = append(keys[:i], keys[i+1:]...)
				values = append(values[:i], values[i+1:]...)
				return t.pager.WritePage(pageNum, SerializeLeaf(keys, values))
			}
		}
		return nil // key not found, no-op
	}

	children, keys := DeserializeInternal(data)
	idx := 0
	for idx < len(keys) && bytes.Compare(keys[idx], key) <= 0 {
		idx++
	}
	return t.delete(children[idx], key)
}
func (t *BTree) ScanAll() (keys, values [][]byte) {
	t.scan(t.rootPage, &keys, &values)
	return
}

func (t *BTree) scan(pageNum uint32, keys, values *[][]byte) {
	data, err := t.pager.ReadPage(pageNum)
	if err != nil {
		return
	}
	if data[0] == NodeLeaf {
		k, v := DeserializeLeaf(data)
		*keys = append(*keys, k...)
		*values = append(*values, v...)
		return
	}
	children, _ := DeserializeInternal(data)
	for _, c := range children {
		t.scan(c, keys, values)
	}
}
