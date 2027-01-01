export async function checkSession(): Promise<'available' | 'signedOut' | 'unavailable'> {
  try {
    const response = await fetch('/api/v1/me', {
      mode: 'same-origin',
      credentials: 'same-origin',
      redirect: 'error',
      cache: 'no-store',
      headers: { Accept: 'application/json' },
      signal: AbortSignal.timeout(10_000),
    })
    if (response.status === 401)
      return 'signedOut'
    if (response.status === 200 && response.headers.get('content-type')?.startsWith('application/json'))
      return 'available'
  }
  catch {
    // Do not expose network diagnostics or untrusted response content in the console.
  }
  return 'unavailable'
}
