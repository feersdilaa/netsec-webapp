<template>
  <main class="profile">
    <div class="container">
      <!-- loading state -->
      <div v-if="loading" class="profile__loading">
        <div class="profile__spinner"></div>
        <span class="label-mono">verifying session</span>
      </div>

      <!-- error state: redirect to home after brief delay -->
      <div v-else-if="error" class="profile__error fade-in">
        <span class="label-mono">session expired</span>
        <p>Redirecting to login...</p>
      </div>

      <!-- authenticated state -->
      <div v-else-if="claims" class="profile__content">
        <div class="profile__greeting">
          <TypingText
            :text="greetingText"
            :speed="70"
            :delay="300"
            @complete="onTypingComplete"
          />
        </div>

        <p class="profile__subtitle fade-in" :class="{ visible: typingDone }">
          Here are the claims extracted from your ID Token.
        </p>

        <div v-if="typingDone">
          <ProfileCard :claims="claims" animation-delay="0.2s" />

          <TokenMetaCard
            v-if="tokenMeta"
            :meta="tokenMeta"
            animation-delay="0.4s"
          />
        </div>
      </div>
    </div>
  </main>
</template>

<script setup>
import { computed, ref, watch } from "vue";
import { useRouter } from "vue-router";
import { useProfile } from "../composables/useProfile.js";
import TypingText from "../components/TypingText.vue";
import ProfileCard from "../components/ProfileCard.vue";
import TokenMetaCard from "../components/TokenMetaCard.vue";

const router = useRouter();
const { claims, tokenMeta, loading, error } = useProfile();
const typingDone = ref(false);

// build the personalized greeting from the user's name or username
const greetingText = computed(() => {
  if (!claims.value) return "";

  const name =
    claims.value.name ||
    claims.value.preferred_username ||
    claims.value.given_name ||
    "User";

  return `Hai, ${name}`;
});

// triggered when the typing animation finishes
function onTypingComplete() {
  typingDone.value = true;
}

// redirect to home if the session is invalid
watch(error, (newError) => {
  if (newError) {
    setTimeout(() => {
      router.push("/");
    }, 2000);
  }
});
</script>

<style scoped>
.profile {
  flex: 1;
  padding: var(--space-2xl) 0;
}

.profile__loading {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: var(--space-lg);
  min-height: 60vh;
}

.profile__spinner {
  width: 32px;
  height: 32px;
  border: 2px solid var(--color-border);
  border-top-color: var(--color-accent);
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
}

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}

.profile__error {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: var(--space-md);
  min-height: 60vh;
  text-align: center;
}

.profile__content {
  max-width: 560px;
  margin: 0 auto;
}

.profile__greeting {
  margin-bottom: var(--space-md);
}

.profile__greeting :deep(.typing-text) {
  font-family: var(--font-heading);
  font-style: italic;
  font-size: 2.5rem;
  font-weight: 500;
  color: var(--color-text-primary);
  line-height: 1.2;
}

.profile__subtitle {
  font-size: 1rem;
  margin-bottom: var(--space-xl);
  opacity: 0;
  transition: opacity var(--transition-slow);
}

.profile__subtitle.visible {
  opacity: 1;
}
</style>
