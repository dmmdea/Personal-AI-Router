// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"time"
)

// vouchingLocator is a locator whose only state is one proof of uuid at ip.
func vouchingLocator(uuid, ip string, provenAt time.Time, now *time.Time) *tailnetLocator {
	return &tailnetLocator{
		verified: map[string]tailnetVerified{ip: {uuid: uuid, at: provenAt}},
		backoff:  map[string]tailnetBackoff{},
		hints:    map[string]tailnetHint{},
		now:      func() time.Time { return *now },
	}
}
