import type { ServerMessage, ClientEvent } from '../types/protocol'

type MessageHandler = (msg: ServerMessage) => void
type StatusHandler = (s: 'idle' | 'connecting' | 'open' | 'closed' | 'reconnecting') => void

const MAX_RETRIES = 10

class WSService {
    private ws: WebSocket | null = null
    private url = ''
    private handler: MessageHandler | null = null
    private onStatus: StatusHandler | null = null
    private manualClose = false
    private retry = 0
    private retryTimer: number | null = null
    private _reqId = 0

    connect(url: string, handler: MessageHandler, onStatus?: StatusHandler) {
        this.url = url
        this.handler = handler
        this.onStatus = onStatus ?? null
        this.manualClose = false
        this.retry = 0
        this.open()
    }

    private open() {
        if (!this.url || !this.handler) return
        this.onStatus?.('connecting')

        if (this.ws) {
            try { this.ws.close() } catch {}
            this.ws = null
        }

        let url = this.url
        const storedUid = localStorage.getItem('uid')
        if (storedUid && !url.includes('uid=')) {
            url += (url.includes('?') ? '&' : '?') + 'uid=' + encodeURIComponent(storedUid)
        }

        this.ws = new WebSocket(url)

        this.ws.onopen = () => {
            this.retry = 0
            this.onStatus?.('open')
        }

        this.ws.onmessage = (ev) => {
            try {
                const msg = JSON.parse(ev.data) as ServerMessage
                this.handler?.(msg)
            } catch {
                console.warn('[WS] invalid message', ev.data)
            }
        }

        this.ws.onclose = () => {
            this.onStatus?.('closed')
            if (!this.manualClose) this.scheduleReconnect()
        }

        this.ws.onerror = () => {
            this.onStatus?.('reconnecting')
        }
    }

    private scheduleReconnect() {
        if (this.manualClose) return
        if (this.retry >= MAX_RETRIES) {
            this.onStatus?.('closed')
            return
        }
        if (this.retryTimer) window.clearTimeout(this.retryTimer)
        const delay = Math.min(8000, 500 * Math.pow(2, this.retry))
        this.retry++
        this.retryTimer = window.setTimeout(() => this.open(), delay)
    }

    send<T>(type: string, payload: T) {
        if (!this.ws || this.ws.readyState !== WebSocket.OPEN) {
            console.warn('[WS] send failed, not open')
            return
        }
        const reqId = `${Date.now()}-${++this._reqId}`
        const evt: ClientEvent<T> = { type, payload, reqId }
        this.ws.send(JSON.stringify(evt))
    }

    close() {
        this.manualClose = true
        if (this.retryTimer) window.clearTimeout(this.retryTimer)
        this.retryTimer = null
        this.ws?.close()
        this.ws = null
        this.onStatus?.('closed')
    }
}

export const wsService = new WSService()
