// mobile/main.go
//go:build !js
// +build !js

package test_mobile

import (
	"encoding/json"
	"fmt"
	"gob_encoder/codec"
	gobcodec "gob_encoder/mobile"
	"gob_encoder/utils"
	"log"
	"testing"
	"time"

	"github.com/openimsdk/protocol/sdkws"
	"google.golang.org/protobuf/proto"
)

// run test file
// go test -v ./...

func TestEncodeGoMobile(t *testing.T) {

	msgData := &sdkws.MsgData{
		SendID: "3738980700",
		RecvID: "3428506725",
		ContentType: 101,
		SessionType: 1,
		Ex: "ex",
	}
	content := map[string]any{
		"content": "Hello",
	}
	newContent := utils.StructToJsonString(content)
	msgData.Content = []byte(newContent)
	fmt.Println("New content", newContent, msgData.Content)

	fmt.Println("fresh message data", msgData)
	msgByte, err := proto.Marshal(msgData)
	if err != nil {
		log.Fatal("Failed to encode protobuf", err)
		return
	}

	wsReq := &codec.GeneralWsReq{
		ReqIdentifier: codec.WSSendMsg,
		Token: "sdfsfeeed",
		SendID: "3738980700",
		OperationID: time.Now().String(),
		MsgIncr: "1",
		Data: msgByte,
	}

	jsonReq, _ := json.Marshal(wsReq)
	encodeReq, err := gobcodec.EncodeMessage(jsonReq)
	if err != nil {
		t.Error("Call encode error", err)
	}

	fmt.Println("Encode result", encodeReq)

	// ===================================
	// Process decode
	// ===================================

	var wsResp codec.GeneralWsResp
	err = codec.NewGobEncoder().Decode(encodeReq, &wsResp)
	if err != nil {
		log.Fatal("Decode failed", err)
	}

	expect := len(msgByte)
	if len(wsResp.Data) != expect {
		t.Error("unexpect result")
	}

	
	var msgDec sdkws.MsgData
	err = proto.Unmarshal(wsResp.Data, &msgDec)
	if err != nil {
		log.Fatal(err.Error())
		return
	}

	fmt.Println("decode result", wsResp.ReqIdentifier)
	fmt.Println("decode result", wsResp.Data)
	fmt.Println("msg bytes", &msgDec)
	
}