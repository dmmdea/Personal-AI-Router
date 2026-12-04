// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestForkRelayCarriesAllForkFields(t *testing.T) {
	const body = `{"GPUs":[{"name":"NVIDIA GeForce RTX 5070 Ti","vram_bytes":17179869184,"utilization_percent":41,"power_watts":210,"temperature_celsius":61},` +
		`{"name":"Intel UHD Graphics 630","vram_bytes":70866960384,"memory_pool":"unified","inference_ready":false},` +
		`{"name":"Hailo-8L","kind":"npu","utilization_unavailable":true,"inference_ready":false,"temperature_celsius":55}],` +
		`"cpu":{"name":"CPU","cores":18,"utilization_percent":12,"power_watts":79,"temperature_celsius":50},"telemetryValid":true,"msSince":12}`
	var decoded NodeInfoResponse
	if err := json.Unmarshal([]byte(body), &decoded); err != nil {
		t.Fatal(err)
	}
	out, _ := json.Marshal(decoded.GPUs)
	for _, want := range []string{`"power_watts":210`, `"temperature_celsius":61`, `"memory_pool":"unified"`, `"inference_ready":false`, `"kind":"npu"`, `"utilization_unavailable":true`} {
		if !strings.Contains(string(out), want) {
			t.Errorf("missing %s in %s", want, out)
		}
	}
	if decoded.CPU == nil || decoded.CPU.PowerWatts != 79 || decoded.CPU.TemperatureCelsius != 50 {
		t.Errorf("cpu = %+v", decoded.CPU)
	}
}
