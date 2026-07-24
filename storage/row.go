package storage

import (
	"encoding/json"
)

func EncodeRow(row map[string]string) []byte {
	data, _ := json.Marshal(row)
	return data
}

func DecodeRow(data []byte) map[string]string {
	var row map[string]string
	json.Unmarshal(data, &row)
	return row
}
