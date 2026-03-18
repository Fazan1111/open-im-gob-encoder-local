package utils

import "encoding/json"

func JsonMarshal(v any) ([]byte, error) {
	m, err := json.Marshal(v)
	return m, err
}

func StructToJsonString(param any) string {
	dataType, _ := JsonMarshal(param)
	dataString := string(dataType)
	return dataString
}