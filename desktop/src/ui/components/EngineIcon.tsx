// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

import type { CSSProperties } from 'react'
import { type EngineType } from '@/shared/types/engines'
import { type WorkloadEngine } from '@/shared/types/workloads'
import { EngineDisplayNames } from '@/shared/constants/engines'
import ollamaIcon from '@/ui/assets/engine-icons/ollama.png?inline'
import lmStudioIcon from '@/ui/assets/engine-icons/lm-studio.png?inline'
import llamaCppIcon from '@/ui/assets/engine-icons/llama-cpp.svg?inline'
import vllmIcon from '@/ui/assets/engine-icons/vllm.svg?inline'

const engineIcons: Record<EngineType, string> = {
    ollama: ollamaIcon,
    'lm-studio': lmStudioIcon,
    'llama-cpp': llamaCppIcon,
    vllm: vllmIcon
}

/**
 * Engine badge. PAIR's engines get their logo; any other identifier (a
 * third-party producer on the workload-manager ingress, e.g. `comfyui`) gets a
 * generic monogram so the card still renders.
 */
export default function EngineIcon({ type, size = 32 }: { type: WorkloadEngine; size?: number }) {
    const dimension = `${size}px`
    const containerStyle: CSSProperties = {
        width: dimension,
        minWidth: dimension,
        maxWidth: dimension,
        height: dimension,
        minHeight: dimension,
        maxHeight: dimension,
        backgroundColor: '#fff',
        borderRadius: '25%',
        overflow: 'hidden'
    }

    if (Object.hasOwn(engineIcons, type)) {
        const engine = type as EngineType
        const imgStyle: CSSProperties = {
            width: '100%',
            height: '100%',
            objectFit: engine === 'lm-studio' ? 'cover' : 'contain'
        }
        return (
            <div style={containerStyle}>
                <img src={engineIcons[engine]} alt={EngineDisplayNames[engine]} style={imgStyle} />
            </div>
        )
    }

    // Unknown engine: a monogram of the identifier's first two letters on a
    // neutral tile, so a third-party producer's card carries a badge instead
    // of an empty slot.
    const label =
        type
            .replace(/[^a-z0-9]/gi, '')
            .slice(0, 2)
            .toUpperCase() || '?'
    const monogramStyle: CSSProperties = {
        ...containerStyle,
        backgroundColor: '#3a3a3a',
        color: '#e6e6e6',
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
        fontSize: `${Math.max(8, Math.round(size * 0.42))}px`,
        fontWeight: 600,
        letterSpacing: '0.02em'
    }
    return (
        <div style={monogramStyle} title={type} aria-label={type}>
            {label}
        </div>
    )
}
