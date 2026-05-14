// ===== Server -> Client =====

import type { ViewState } from './view'

export type HelloMsg = {
    type: 'hello'
    uid: string
}

export type SnapshotMsg = {
    type: 'snapshot'
    state: ViewState
    ackReqId?: string
}

export type ErrorMsg = {
    type: 'error'
    code: string
    category: 'proto' | 'business' | 'system'
    message: string
}

export type NoticeMsg = {
    type: 'notice'
    message: string
}

export type ServerMessage =
    | HelloMsg
    | SnapshotMsg
    | ErrorMsg
    | NoticeMsg

// ===== Client -> Server =====

export type ClientEvent<T = any> = {
    type: string
    payload: T
    reqId?: string
}
