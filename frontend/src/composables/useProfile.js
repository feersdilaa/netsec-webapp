import { ref, onMounted } from 'vue'

// composable to fetch user profile data from the backend api.
// sends credentials (cookies) with the request so the backend
// can read the session_token http-only cookie.
export function useProfile() {
  const profile = ref(null)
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

      profile.value = await response.json()
    } catch (err) {
      error.value = err.message
    } finally {
      loading.value = false
    }
  }

  onMounted(fetchProfile)

  return { profile, loading, error }
}
