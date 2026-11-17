
const TOKEN_KEY = 'forma_admin_token'

export function getAdminToken(): string | null {
  return sessionStorage.getItem(TOKEN_KEY)
}

export function clearAdminToken() {
  sessionStorage.removeItem(TOKEN_KEY)
}

export function isAdminLoggedIn(): boolean {
  return Boolean(getAdminToken())
}

export async function adminLogin(email: string, password: string) {
  const response = await fetch('/api/admin/auth/login', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json'
    },
    body: JSON.stringify({ email, password })
  })

  if (response.status === 401) {
    throw new Error('Неверный email или пароль')
  }

  if (response.status === 429) {
    throw new Error('Слишком много попыток. Попробуйте позже.')
  }

  if (!response.ok) {
    throw new Error('Ошибка сервера. Проверьте подключение.')
  }

  const data: {
    token: string
    expires_at: string
  } = await response.json()

  sessionStorage.setItem(TOKEN_KEY, data.token)

  return data
}

export async function adminLogout() {
  const token = getAdminToken()

  try {
    if (token) {
      await fetch('/api/admin/auth/logout', {
        method: 'POST',
        headers: {
          Authorization: `Bearer ${token}`
        }
      })
    }
  } finally {
    clearAdminToken()
  }
}

export class AdminApiError extends Error {
  constructor(public readonly status: number, public readonly fields: Record<string, string>) {
    super(`Ошибка API: ${status}`)
  }
}

export async function adminRequest<T>(
  path: string,
  options: RequestInit = {}
): Promise<T> {
  const token = getAdminToken()

  if (!token) {
    throw new Error('Необходимо войти в админку')
  }

  const headers = new Headers(options.headers)
  headers.set('Authorization', `Bearer ${token}`)

  const response = await fetch(`/api/admin${path}`, {
    ...options,
    headers
  })

  if (response.status === 401) {
    clearAdminToken()
    window.location.reload()
    throw new Error('Сессия истекла. Войдите заново.')
  }

  if (!response.ok) {
    const data = await response.json().catch(() => null) as {
      error?: { fields?: Record<string, string> }
    } | null
    throw new AdminApiError(response.status, data?.error?.fields ?? {})
  }

  if (response.status === 204) {
    return undefined as T
  }

  return response.json() as Promise<T>
}
