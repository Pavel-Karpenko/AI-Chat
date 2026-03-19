// Access token — только в памяти (не в sessionStorage, чтобы не восстанавливать просроченный)
let accessToken: string | null = null

export const tokenStore = {
  get: (): string | null => accessToken,
  set: (token: string) => { accessToken = token },
  clear: () => { accessToken = null },
}
