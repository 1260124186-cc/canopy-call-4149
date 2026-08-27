package telemetry

import "encoding/json"

type Health struct {
	Status  string `json:"status"`
	Version string `json:"version"`
}

func EncodeHealth() []byte { b, _ := json.Marshal(Health{Status: "ok", Version: "1"}); return b }
