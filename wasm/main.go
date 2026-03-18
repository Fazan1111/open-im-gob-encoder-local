// wasm/main.go
//go:build js
// +build js

package main

import (
	"fmt"
	"gob_encoder/codec"
	"syscall/js"
)

func encode(this js.Value, args []js.Value) interface{} {
	if len(args) == 0 {
		fmt.Println("decode: missing argument")
		return nil
	}

	obj := args[0]

	jsData := obj.Get("data")
	length := jsData.Length()
	goData := make([]byte, length)
	js.CopyBytesToGo(goData, jsData)

	req := codec.GeneralWsReq{
		ReqIdentifier: int(obj.Get("reqIdentifier").Float()),
		Token: string(obj.Get("token").String()),
		SendID: string(obj.Get("sendID").String()),
		OperationID: string(obj.Get("OperationID").String()),
		MsgIncr: string(obj.Get("msgIncr").String()),
		Data: goData,
	}

	fmt.Println("client req", req)

	encoder := codec.NewGobEncoder()
	byteData, err := encoder.Encode(req)
	if err != nil {
		println("encode gob payload failed", err)
		return nil
	}

	uint8Array := js.Global().Get("Uint8Array").New(len(byteData))
	js.CopyBytesToJS(uint8Array, byteData)
	return uint8Array
}

func decode(this js.Value, args []js.Value) interface{} {
	jsBuf := args[0]
	length := jsBuf.Length()
	data := make([]byte, length)
	js.CopyBytesToGo(data, jsBuf)
	fmt.Println("data bytes", data)

	var wsData codec.GeneralWsResp
	err := codec.NewGobEncoder().Decode(data, &wsData)
	if err != nil {
    fmt.Println("decode error:", err)
    return nil
	}

	uint8Array := js.Global().Get("Uint8Array").New(len(wsData.Data))
	js.CopyBytesToJS(uint8Array, wsData.Data)
	
	fmt.Println("msg byte", wsData.Data)
	obj := js.Global().Get("Object").New()
	obj.Set("reqIdentifier", wsData.ReqIdentifier)
	obj.Set("errCode", wsData.ErrCode)

	if wsData.ErrMsg == "" {
		obj.Set("errMsg", nil)
	} else {
		obj.Set("errMsg", wsData.ErrMsg)
	}

	if wsData.MsgIncr == "" || wsData.MsgIncr == "<undefined>" {
		obj.Set("msgIncr", nil)
	} else {
		obj.Set("msgIncr", wsData.MsgIncr)
	}

	if wsData.OperationID == "" || wsData.OperationID == "<undefined>" {
		obj.Set("operationID", nil)
	} else {
		obj.Set("operationID", wsData.OperationID)
	}

	if len(wsData.Data) > 0 {
		uint8Array := js.Global().Get("Uint8Array").New(len(wsData.Data))
		js.CopyBytesToJS(uint8Array, wsData.Data)
		obj.Set("data", uint8Array)
	} else {
		obj.Set("data", nil)
	}

	return obj
}

func main() {
	js.Global().Set("encodeMessage", js.FuncOf(encode))
	js.Global().Set("decodeMessage", js.FuncOf(decode))

	select {}
}