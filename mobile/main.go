// mobile/main.go
//go:build !js
// +build !js

package gobcodec

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"gob_encoder/codec"
	"reflect"
)

func EncodeMessage(jsonByte []byte) ([]byte, error) {
	var wsReq codec.GeneralWsReq
	err := json.Unmarshal(jsonByte, &wsReq); if err != nil {
		return nil, err
	}

	if (reflect.TypeOf(wsReq.Data).Kind() == reflect.String) {
		msgByte, err := base64.StdEncoding.DecodeString(string(wsReq.Data))
		if err != nil {
			return  nil, err
		}
		wsReq.Data = msgByte
	}

	result, err := codec.NewGobEncoder().Encode(wsReq)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func DecodeMessage(data []byte) (string, error) {
	if len(data) <= 0 {
		fmt.Println("Go codex: Empty data")
		return "", errors.New("Empty data length")
	}

	var wsData codec.GeneralWsResp
	err := codec.NewGobEncoder().Decode(data, &wsData); if err != nil {
		fmt.Println("Go codex: ", err)
		return "", err
	}

	jsonB, err := json.Marshal(wsData); if err != nil {
		fmt.Println("Gl codex: json encode error", err)
		return "", err
	}

	return string(jsonB), nil
}
