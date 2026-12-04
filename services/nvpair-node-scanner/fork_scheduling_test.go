// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"nvpair-shared/noderec"
)

// Fork: non-GPU rows (npu/board kinds, inference_ready:false iGPUs) must never raise
// the node's scheduling utilization, for the local node (acceptLocalNodeInfo)...
func TestForkLocalNodeInfo_NonGPURowsDoNotRaiseSchedulingUtilization(t *testing.T) {
	notReady := false
	want := NodeInfoResponse{
		HostUUID: "self-uuid",
		GPUs: []GPUInfo{
			{Name: "NVIDIA GeForce RTX 5090", UtilizationPercent: 20},
			{Name: "Hailo-8L", Kind: noderec.GPUKindAccelerator, UtilizationPercent: 95},
			{Name: "Intel UHD", UtilizationPercent: 80, InferenceReady: &notReady},
		},
		TelemetryValid: true,
		MSSince:        10,
	}
	d := newSelfTestDaemon("self-uuid", "192.0.2.17")
	d.reg.register(noderec.RegisterParams{Service: noderec.ServiceNodeInfo, Port: 14318})
	params, err := json.Marshal(noderec.LocalNodeInfoParams{Info: want, CapturedAt: time.Now().UnixMilli()})
	require.NoError(t, err)
	var output bytes.Buffer
	d.codec = NewCodec(&output)
	require.True(t, d.handle(&Message{Method: "discovery:local-node-info", Params: params}))
	var telemetry noderec.NodeTelemetry
	dec := json.NewDecoder(&output)
	for dec.More() {
		var msg Message
		require.NoError(t, dec.Decode(&msg))
		if msg.Method == noderec.NotifyNodeTelemetry {
			require.NoError(t, json.Unmarshal(msg.Params, &telemetry))
		}
	}
	assert.Equal(t, uint32(20), telemetry.GPUUtilizationPct)
}

func TestForkMergeLeavesAHeardMemberAloneAndOnlyAddsAnOverlayRecordWhenSilent(t *testing.T) {
	heard := RawNode{ID: "MemberHost", Addresses: []string{"192.168.1.20"},
		TXT: noderec.NodeRecord{HostUUID: uuidMember, ClusterUUID: uuidMember, IP: "192.168.1.20", Services: map[noderec.ServiceKey]int{noderec.ServiceNodeInfo: 14318}}.TXT()}
	m := newTailnetMerge(func() map[string]tailnetHint {
		return map[string]tailnetHint{uuidMember: {uuid: uuidMember, ip: overlayIP, hostName: "member"}}
	})
	key := nodeDiscoveryRecordID(heard)
	out := m.supplement(map[string]RawNode{key: heard})
	require.Len(t, out, 1)
	assert.Equal(t, heard, out[key], "a heard record must keep its addresses (and so its discoveryRecordId)")
	// silent: carried twice, then replaced by the overlay-only record
	for i := 0; i < tailnetCarryScans-1; i++ {
		out = m.supplement(map[string]RawNode{})
		require.Len(t, out, 1)
		for _, n := range out {
			assert.Equal(t, heard, n)
		}
	}
	out = m.supplement(map[string]RawNode{})
	require.Len(t, out, 1)
	for _, n := range out {
		assert.True(t, isOverlayRecord(n))
		assert.Equal(t, []string{overlayIP}, n.Addresses)
	}
}

func TestForkWithOverlayKeepsPeerOrderAndTakesTheLastSlot(t *testing.T) {
	assert.Equal(t, []string{"192.0.2.2", "172.17.5.1", overlayIP}, withOverlay([]string{"192.0.2.2", "172.17.5.1"}, []string{overlayIP}))
	full := []string{"192.0.2.2", "192.0.2.3", "192.0.2.4", "192.0.2.5"}
	assert.Equal(t, []string{"192.0.2.2", "192.0.2.3", "192.0.2.4", overlayIP}, withOverlay(full, []string{overlayIP}))
	assert.Equal(t, full, withOverlay(full, nil))
}
