import { defineStore } from 'pinia'
import { wsService } from '../services/ws'
import type { ServerMessage } from '../types/protocol'
import type { ViewState } from '../types/view'

type MessageItem = {
    id: number
    level: 'error' | 'notice'
    text: string
}

export const useGameStore = defineStore('game', {
    state: () => ({
        uid: null as string | null,      // 来自 hello
        view: null as ViewState | null,   // ViewState 强类型
        connected: false,

        messages: [] as MessageItem[],
        _msgId: 0,
        wsStatus: 'idle' as 'idle' | 'connecting' | 'open' | 'closed' | 'reconnecting',

    }),

    actions: {
        connect(wsUrl: string) {
            wsService.connect(wsUrl, this.handleServerMessage, (s) => {
                this.wsStatus = s
            })
        },

        handleServerMessage(msg: ServerMessage) {
            switch (msg.type) {
                case 'hello':
                    this.uid = msg.uid
                    localStorage.setItem('uid', msg.uid)
                    break

                case 'snapshot':
                    // authoritative：整包替换
                    this.view = msg.state
                    break

                case 'error':
                    this.pushMessage('error', msg.message)
                    break

                case 'notice':
                    this.pushMessage('notice', msg.message)
                    break

                default:
                    console.warn('[store] unknown message', msg)
            }
        },

        sendEvent<T>(type: string, payload: T) {
            wsService.send(type, payload)
        },

        pushMessage(level: 'error' | 'notice', text: string) {
            this.messages.push({
                id: ++this._msgId,
                level,
                text,
            })

            // 只保留最近 50 条（UI 默认展示 5）
            if (this.messages.length > 50) {
                this.messages.shift()
            }
        },

        disconnect() {
            wsService.close()
            this.wsStatus = 'closed'
        },
    },
})
