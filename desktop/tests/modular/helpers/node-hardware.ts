// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

import type { getModularBridgeState } from '@/electron/service-bridge/modular-state'

type BridgeState = ReturnType<typeof getModularBridgeState>
type NodeInfo = Record<string, unknown> & { hostUuid: string }

// Hardware reaches the bridge only through the broker: a pinned row announced
// by `discovery:nodes-changed`, then `discovery:node-info` pushes, each stamped
// with an `observedAt` newer than the last (the bridge drops replays).
let observedAt = 1_000_000

/** Registers a pinned node so hardware pushes have a row to land on. */
export function announceNode(
    state: BridgeState,
    hostUuid: string,
    ipAddress: string,
    name: string = hostUuid
): void {
    state.handleNotification({
        source: 'broker',
        method: 'discovery:nodes-changed',
        params: {
            nodes: [
                {
                    hostUuid,
                    discoveryRecordId: `record:${hostUuid}`,
                    identityVerification: 'pinned',
                    name,
                    ipAddress,
                    port: 14318
                }
            ]
        }
    })
}

/** Pushes one fresh hardware sample for an announced node. */
export function pushNodeInfo(state: BridgeState, hostUuid: string, info: NodeInfo): void {
    state.handleNotification({
        source: 'broker',
        method: 'discovery:node-info',
        params: {
            hostUuid,
            discoveryRecordId: `record:${hostUuid}`,
            identityVerification: 'pinned',
            info: { ...info, hostUuid, observedAt: ++observedAt }
        }
    })
}
