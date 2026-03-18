# Build for web app (web assembly)

## Build for web assembly

cmd:

```
make web
```

## Load wasm file in frontend

### 1. import script

```
<script src="your-path/wasm_exec.js"></script>
```

### 2. Init web assembly

```
async function initWasm() {
  const go = new Go();
  const result = await WebAssembly.instantiateStreaming(
    fetch("your-path/gobEncoder.wasm"),
    go.importObject,
  );

  go.run(result.instance);
}
```

function encodeWsReq(data: GeneralWsReq): uint8Array<any> {}
function decodeWsResp(bytes: Uint8Array<any>): GeneralWsResp {}

# Struct

```
type GeneralWsReq struct {
	ReqIdentifier int    `json:"reqIdentifier"`
	Token         string `json:"token"`
	SendID        string `json:"sendID"`
	OperationID   string `json:"operationID"`
	MsgIncr       string `json:"msgIncr"`
	Data          []byte `json:"data"` // proto buffer
}

type GeneralWsResp struct {
	ReqIdentifier int    `json:"reqIdentifier"`
	ErrCode       int    `json:"errCode"`
	ErrMsg        string `json:"errMsg"`
	MsgIncr       string `json:"msgIncr"`
	OperationID   string `json:"operationID"`
	Data          []byte `json:"data"` // proto buffer
}
```
