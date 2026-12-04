// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package main

import "encoding/json"

// wireBytes encodes a typed response the way the HTTP and IPC writers do, for
// tests that inspect the wire form.
func wireBytes(resp NodeInfoResponse) []byte {
	body, _ := json.Marshal(resp)
	return body
}
