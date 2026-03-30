<template>
  <div class="profile-card fade-in-up" :style="{ animationDelay: animationDelay }">
    <div class="profile-card__header">
      <div class="profile-card__avatar">
        <span class="profile-card__avatar-text">{{ avatarInitial }}</span>
      </div>
      <div class="profile-card__identity">
        <h3 class="profile-card__name">{{ claims.name || claims.preferred_username || 'User' }}</h3>
        <span class="label-mono">{{ claims.email || 'no email provided' }}</span>
      </div>
    </div>

    <div class="profile-card__divider"></div>

    <div class="profile-card__claims">
      <div
        v-for="(value, key) in displayClaims"
        :key="key"
        class="profile-card__claim"
      >
        <span class="profile-card__claim-label label-mono">{{ formatLabel(key) }}</span>
        <span class="profile-card__claim-value">{{ formatValue(value) }}</span>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  claims: {
    type: Object,
    required: true
  },
  animationDelay: {
    type: String,
    default: '0.3s'
  }
})

// compute the avatar initial from the user's name or username
const avatarInitial = computed(() => {
  const name = props.claims.name || props.claims.preferred_username || 'U'
  return name.charAt(0).toUpperCase()
})

// filter out empty values and present all non-empty claims
const displayClaims = computed(() => {
  const result = {}
  const entries = Object.entries(props.claims)

  for (const [key, value] of entries) {
    if (value !== '' && value !== null && value !== undefined) {
      result[key] = value
    }
  }

  return result
})

// convert snake_case or camelCase keys to readable labels
function formatLabel(key) {
  return key.replace(/_/g, ' ')
}

// format boolean values as readable strings
function formatValue(value) {
  if (typeof value === 'boolean') {
    return value ? 'yes' : 'no'
  }
  return String(value)
}
</script>

<style scoped>
.profile-card {
  background-color: var(--color-bg-card);
  border-radius: var(--radius-lg);
  padding: var(--space-xl);
  box-shadow: 0 2px 12px var(--color-shadow);
  border: 1px solid var(--color-border);
  transition: box-shadow var(--transition-normal);
}

.profile-card:hover {
  box-shadow: 0 4px 24px var(--color-shadow-hover);
}

.profile-card__header {
  display: flex;
  align-items: center;
  gap: var(--space-lg);
}

.profile-card__avatar {
  width: 56px;
  height: 56px;
  border-radius: 50%;
  background: linear-gradient(135deg, var(--color-accent), var(--color-accent-hover));
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.profile-card__avatar-text {
  font-family: var(--font-heading);
  font-size: 1.5rem;
  font-weight: 600;
  color: #ffffff;
  font-style: italic;
}

.profile-card__identity {
  display: flex;
  flex-direction: column;
  gap: var(--space-xs);
}

.profile-card__name {
  font-size: 1.25rem;
  font-style: italic;
}

.profile-card__divider {
  height: 1px;
  background-color: var(--color-border);
  margin: var(--space-lg) 0;
}

.profile-card__claims {
  display: flex;
  flex-direction: column;
  gap: var(--space-md);
}

.profile-card__claim {
  display: flex;
  flex-direction: column;
  gap: var(--space-xs);
  padding: var(--space-sm) 0;
}

.profile-card__claim-label {
  margin-bottom: 2px;
}

.profile-card__claim-value {
  font-family: var(--font-body);
  font-size: 0.95rem;
  font-weight: 500;
  color: var(--color-text-primary);
  word-break: break-all;
}
</style>
