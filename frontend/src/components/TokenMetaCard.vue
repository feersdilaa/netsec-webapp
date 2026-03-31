<template>
  <div class="token-meta fade-in-up" :style="{ animationDelay: animationDelay }">
    <div class="token-meta__header">
      <span class="token-meta__icon">&#x1f512;</span>
      <h3 class="token-meta__title">Token Metadata</h3>
    </div>

    <div class="token-meta__divider"></div>

    <div class="token-meta__grid">
      <div class="token-meta__item" v-if="meta.iss">
        <span class="token-meta__label label-mono">issuer</span>
        <span class="token-meta__value token-meta__value--mono">{{ meta.iss }}</span>
      </div>

      <div class="token-meta__item" v-if="meta.aud">
        <span class="token-meta__label label-mono">audience</span>
        <span class="token-meta__value token-meta__value--mono">{{ meta.aud }}</span>
      </div>

      <div class="token-meta__item" v-if="meta.sid">
        <span class="token-meta__label label-mono">session id</span>
        <span class="token-meta__value token-meta__value--mono">{{ meta.sid }}</span>
      </div>

      <div class="token-meta__item" v-if="meta.jti">
        <span class="token-meta__label label-mono">jwt id</span>
        <span class="token-meta__value token-meta__value--mono">{{ meta.jti }}</span>
      </div>

      <div class="token-meta__item" v-if="meta.nonce">
        <span class="token-meta__label label-mono">nonce</span>
        <span class="token-meta__value token-meta__value--mono">{{ meta.nonce }}</span>
      </div>

      <div class="token-meta__divider"></div>

      <div class="token-meta__timestamps">
        <div class="token-meta__time-item" v-if="meta.auth_time">
          <span class="token-meta__label label-mono">auth time</span>
          <span class="token-meta__value">{{ formatTimestamp(meta.auth_time) }}</span>
          <span class="token-meta__relative">{{ relativeTime(meta.auth_time) }}</span>
        </div>

        <div class="token-meta__time-item" v-if="meta.iat">
          <span class="token-meta__label label-mono">issued at</span>
          <span class="token-meta__value">{{ formatTimestamp(meta.iat) }}</span>
          <span class="token-meta__relative">{{ relativeTime(meta.iat) }}</span>
        </div>

        <div class="token-meta__time-item" v-if="meta.exp">
          <span class="token-meta__label label-mono">expires at</span>
          <span class="token-meta__value">{{ formatTimestamp(meta.exp) }}</span>
          <span class="token-meta__relative" :class="{ 'token-meta__relative--warn': isExpiringSoon }">
            {{ relativeTime(meta.exp) }}
          </span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  meta: {
    type: Object,
    required: true
  },
  animationDelay: {
    type: String,
    default: '0.4s'
  }
})

// format unix timestamp to a readable date string
function formatTimestamp(unix) {
  if (!unix || unix <= 0) return '-'
  const date = new Date(unix * 1000)
  return date.toLocaleString('en-GB', {
    year: 'numeric',
    month: 'short',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
    hour12: false
  })
}

// compute relative time string from a unix timestamp
function relativeTime(unix) {
  if (!unix || unix <= 0) return ''
  const now = Date.now() / 1000
  const diff = unix - now

  if (diff > 0) {
    const minutes = Math.floor(diff / 60)
    const hours = Math.floor(minutes / 60)
    if (hours > 0) return `in ${hours}h ${minutes % 60}m`
    if (minutes > 0) return `in ${minutes}m`
    return `in ${Math.floor(diff)}s`
  } else {
    const elapsed = Math.abs(diff)
    const minutes = Math.floor(elapsed / 60)
    const hours = Math.floor(minutes / 60)
    if (hours > 0) return `${hours}h ${minutes % 60}m ago`
    if (minutes > 0) return `${minutes}m ago`
    return `${Math.floor(elapsed)}s ago`
  }
}

// check if token expires within 5 minutes
const isExpiringSoon = computed(() => {
  if (!props.meta.exp) return false
  const now = Date.now() / 1000
  return (props.meta.exp - now) < 300
})
</script>

<style scoped>
.token-meta {
  margin-top: var(--space-lg);
  background-color: var(--color-bg-card);
  border-radius: var(--radius-lg);
  padding: var(--space-xl);
  box-shadow: 0 2px 12px var(--color-shadow);
  border: 1px solid var(--color-border);
  transition: box-shadow var(--transition-normal);
}

.token-meta:hover {
  box-shadow: 0 4px 24px var(--color-shadow-hover);
}

.token-meta__header {
  display: flex;
  align-items: center;
  gap: var(--space-sm);
}

.token-meta__icon {
  font-size: 1.2rem;
}

.token-meta__title {
  font-size: 1.1rem;
  font-style: italic;
  font-weight: 500;
}

.token-meta__divider {
  height: 1px;
  background-color: var(--color-border);
  margin: var(--space-lg) 0;
}

.token-meta__grid {
  display: flex;
  flex-direction: column;
  gap: var(--space-md);
}

.token-meta__item {
  display: flex;
  flex-direction: column;
  gap: var(--space-xs);
  padding: var(--space-sm) 0;
}

.token-meta__label {
  margin-bottom: 2px;
}

.token-meta__value {
  font-family: var(--font-body);
  font-size: 0.95rem;
  font-weight: 500;
  color: var(--color-text-primary);
}

.token-meta__value--mono {
  font-family: 'SF Mono', 'Fira Code', 'Cascadia Code', monospace;
  font-size: 0.85rem;
  word-break: break-all;
  background-color: var(--color-bg-secondary);
  padding: 4px 8px;
  border-radius: var(--radius-sm);
}

.token-meta__timestamps {
  display: flex;
  flex-direction: column;
  gap: var(--space-md);
}

.token-meta__time-item {
  display: flex;
  flex-direction: column;
  gap: var(--space-xs);
  padding: var(--space-sm) 0;
}

.token-meta__relative {
  font-family: var(--font-body);
  font-size: 0.8rem;
  color: var(--color-text-secondary);
  font-style: italic;
}

.token-meta__relative--warn {
  color: #e67e22;
  font-weight: 600;
}
</style>
