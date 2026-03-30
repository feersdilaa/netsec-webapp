<template>
  <nav class="navbar">
    <div class="navbar__inner container">
      <router-link to="/" class="navbar__brand">
        <span class="navbar__logo">RP</span>
        <span class="navbar__title">OIDC Client</span>
      </router-link>

      <button
        v-if="showLogout"
        id="logout-button"
        class="navbar__logout"
        @click="handleLogout"
      >
        Logout
      </button>
    </div>
  </nav>
</template>

<script setup>
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'

const route = useRoute()
const router = useRouter()

// only show the logout button when user is on the profile page
const showLogout = computed(() => route.path === '/profile')

// send logout request to backend, clear cookie, and redirect home
async function handleLogout() {
  try {
    await fetch('/api/logout', {
      method: 'POST',
      credentials: 'include'
    })
  } catch {
    // proceed with redirect even if the request fails
  }

  router.push('/')
}
</script>

<style scoped>
.navbar {
  padding: var(--space-md) 0;
  border-bottom: 1px solid var(--color-border);
  background-color: var(--color-bg-primary);
  position: sticky;
  top: 0;
  z-index: 100;
  backdrop-filter: blur(8px);
}

.navbar__inner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  max-width: 720px;
}

.navbar__brand {
  display: flex;
  align-items: center;
  gap: var(--space-sm);
  text-decoration: none;
  color: var(--color-text-primary);
}

.navbar__logo {
  font-family: var(--font-mono);
  font-size: 0.7rem;
  font-weight: 500;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  background-color: var(--color-text-primary);
  color: var(--color-bg-primary);
  padding: 4px 8px;
  border-radius: var(--radius-sm);
}

.navbar__title {
  font-family: var(--font-body);
  font-size: 0.9rem;
  font-weight: 600;
  color: var(--color-text-primary);
}

.navbar__logout {
  font-family: var(--font-body);
  font-size: 0.85rem;
  font-weight: 500;
  color: var(--color-text-secondary);
  background: none;
  border: 1px solid var(--color-border);
  padding: 6px 16px;
  border-radius: var(--radius-full);
  cursor: pointer;
  transition:
    color var(--transition-fast),
    border-color var(--transition-fast),
    background-color var(--transition-fast);
}

.navbar__logout:hover {
  color: var(--color-accent);
  border-color: var(--color-accent);
  background-color: var(--color-accent-light);
}
</style>
