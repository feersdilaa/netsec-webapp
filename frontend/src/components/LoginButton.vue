<template>
  <a
    id="login-button"
    class="login-button"
    href="/api/login"
    role="button"
  >
    <span class="login-button__text">Login with OIDC Provider</span>
    <span class="login-button__arrow">&rarr;</span>
  </a>
</template>

<script setup>
// no logic needed; the anchor tag redirects to backend /api/login
</script>

<style scoped>
.login-button {
  display: inline-flex;
  align-items: center;
  gap: var(--space-sm);
  padding: var(--space-md) var(--space-xl);
  background-color: var(--color-accent);
  color: #ffffff;
  font-family: var(--font-body);
  font-size: 1rem;
  font-weight: 600;
  letter-spacing: 0.01em;
  text-decoration: none;
  border: none;
  border-radius: var(--radius-full);
  cursor: pointer;
  transition:
    transform var(--transition-normal),
    box-shadow var(--transition-normal),
    background-color var(--transition-fast);
  box-shadow: 0 2px 8px rgba(201, 100, 66, 0.2);
}

.login-button:hover {
  transform: translateY(-2px);
  background-color: var(--color-accent-hover);
  box-shadow: 0 6px 20px rgba(201, 100, 66, 0.3);
}

.login-button:active {
  transform: translateY(0);
  box-shadow: 0 2px 8px rgba(201, 100, 66, 0.2);
}

.login-button__arrow {
  display: inline-block;
  transition: transform var(--transition-normal);
  font-size: 1.1em;
}

.login-button:hover .login-button__arrow {
  transform: translateX(4px);
}
</style>
