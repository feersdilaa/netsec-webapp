import { ref, onMounted } from 'vue'

// composable to fetch user profile data from the backend api.
// sends credentials (cookies) with the request so the backend
// can read the session_token http-only cookie.
// returns separate refs for user claims and token metadata.
export function useProfile() {
  const claims = ref(null)
  const tokenMeta = ref(null)
  const loading = ref(true)
  const error = ref(null)

  const fetchProfile = async () => {
    try {
      const response = await fetch('/api/profile', {
        credentials: 'include'
      })

      if (!response.ok) {
        throw new Error('unauthorized')
      }

      const data = await response.json()
      claims.value = data.claims
      tokenMeta.value = data.token_meta
    } catch (err) {
      error.value = err.message
    } finally {
      loading.value = false
    }
  }

  onMounted(fetchProfile)

  return { claims, tokenMeta, loading, error }
}
