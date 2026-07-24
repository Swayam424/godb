package storage

import "encoding/binary"

const (
	NodeInternal = 0
	NodeLeaf     = 1
)

func SerializeLeaf(keys, values [][]byte) []byte {
	buf := make([]byte, PageSize)
	buf[0] = NodeLeaf
	binary.LittleEndian.PutUint32(buf[1:5], uint32(len(keys)))

	offset := 5
	for i := range keys {
		k, v := keys[i], values[i]
		binary.LittleEndian.PutUint16(buf[offset:], uint16(len(k)))
		offset += 2
		copy(buf[offset:], k)
		offset += len(k)

		binary.LittleEndian.PutUint16(buf[offset:], uint16(len(v)))
		offset += 2
		copy(buf[offset:], v)
		offset += len(v)
	}
	return buf
}

func DeserializeLeaf(data []byte) (keys, values [][]byte) {
	numKeys := binary.LittleEndian.Uint32(data[1:5])
	offset := 5
	for i := uint32(0); i < numKeys; i++ {
		kLen := binary.LittleEndian.Uint16(data[offset:])
		offset += 2
		k := make([]byte, kLen)
		copy(k, data[offset:offset+int(kLen)])
		offset += int(kLen)

		vLen := binary.LittleEndian.Uint16(data[offset:])
		offset += 2
		v := make([]byte, vLen)
		copy(v, data[offset:offset+int(vLen)])
		offset += int(vLen)

		keys = append(keys, k)
		values = append(values, v)
	}
	return
}
