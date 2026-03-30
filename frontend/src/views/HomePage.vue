<template>
  <main class="home">
    <div class="container">
      <div class="home__content">
        <span class="label-mono home__badge">openid connect relying party</span>

        <h1 class="home__title">
          Identity, <br />simplified.
        </h1>

        <p class="home__description">
          A minimalist OIDC client application for comparing identity providers.
          Authenticate securely through Keycloak or Ory Hydra using the
          Authorization Code Flow.
        </p>

        <div class="home__actions">
          <LoginButton />
        </div>

        <div class="home__info">
          <div class="home__info-item">
            <span class="label-mono">protocol</span>
            <span class="home__info-value">OpenID Connect</span>
          </div>
          <div class="home__info-item">
            <span class="label-mono">flow</span>
            <span class="home__info-value">Authorization Code</span>
          </div>
          <div class="home__info-item">
            <span class="label-mono">session</span>
            <span class="home__info-value">Stateless (JWT)</span>
          </div>
        </div>
      </div>
    </div>
  </main>
</template>

<script setup>
import LoginButton from '../components/LoginButton.vue'
</script>

<style scoped>
.home {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: var(--space-2xl) 0;
}

.home__content {
  text-align: center;
  max-width: 560px;
  margin: 0 auto;
}

.home__badge {
  display: inline-block;
  padding: 6px 14px;
  background-color: var(--color-bg-secondary);
  border-radius: var(--radius-full);
  margin-bottom: var(--space-xl);
  animation: fadeInUp 0.6s ease both;
}

.home__title {
  font-size: 3.5rem;
  line-height: 1.1;
  margin-bottom: var(--space-lg);
  animation: fadeInUp 0.6s ease 0.1s both;
}

.home__description {
  font-size: 1.1rem;
  max-width: 440px;
  margin: 0 auto var(--space-xl);
  animation: fadeInUp 0.6s ease 0.2s both;
}

.home__actions {
  margin-bottom: var(--space-2xl);
  animation: fadeInUp 0.6s ease 0.3s both;
}

.home__info {
  display: flex;
  justify-content: center;
  gap: var(--space-xl);
  padding-top: var(--space-xl);
  border-top: 1px solid var(--color-border);
  animation: fadeInUp 0.6s ease 0.4s both;
}

.home__info-item {
  display: flex;
  flex-direction: column;
  gap: var(--space-xs);
}

.home__info-value {
  font-family: var(--font-body);
  font-size: 0.9rem;
  font-weight: 600;
  color: var(--color-text-primary);
}

@media (max-width: 600px) {
  .home__title {
    font-size: 2.5rem;
  }

  .home__info {
    flex-direction: column;
    align-items: center;
    gap: var(--space-lg);
  }

  .home__info-item {
    align-items: center;
  }
}
</style>
