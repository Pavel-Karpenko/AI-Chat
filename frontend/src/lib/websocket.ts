type MessageHandler = (frame: { type: string; payload: Record<string, unknown> }) => void

export class ChatSocket {
  private ws: WebSocket | null = null
  private getURL: () => string    // ленивый — берёт токен в момент connect
  private handler: MessageHandler | null = null
  private reconnectDelay = 1000
  private closed = false

  constructor(getURL: () => string) {
    this.getURL = getURL
  }

  connect() {
    this.closed = false
    const url = this.getURL()

    // Не подключаться если токен ещё не готов
    if (!url || url.endsWith('token=null') || url.endsWith('token=')) {
      setTimeout(() => this.connect(), 500)
      return
    }

    this.ws = new WebSocket(url)

    this.ws.onmessage = (e) => {
      try {
        const frame = JSON.parse(e.data)
        this.handler?.(frame)
      } catch {
        // ignore malformed frames
      }
    }

    this.ws.onclose = () => {
      if (!this.closed) {
        setTimeout(() => this.connect(), Math.min(this.reconnectDelay, 30000))
        this.reconnectDelay = Math.min(this.reconnectDelay * 2, 30000)
      }
    }

    this.ws.onopen = () => {
      this.reconnectDelay = 1000
    }
  }

  onMessage(handler: MessageHandler) {
    this.handler = handler
  }

  send(payload: unknown) {
    if (this.ws?.readyState === WebSocket.OPEN) {
      this.ws.send(JSON.stringify(payload))
    }
  }

  close() {
    this.closed = true
    this.ws?.close()
  }
}
