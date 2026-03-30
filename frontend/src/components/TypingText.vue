<template>
  <span class="typing-text">
    <span class="typed-content">{{ displayedText }}</span>
    <span
      v-if="showCursor"
      class="cursor"
      :class="{ 'cursor--blink': isComplete }"
    >|</span>
  </span>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'

// props for controlling the typing animation behavior
const props = defineProps({
  text: {
    type: String,
    required: true
  },
  speed: {
    type: Number,
    default: 80
  },
  delay: {
    type: Number,
    default: 500
  }
})

const emit = defineEmits(['complete'])

const displayedText = ref('')
const isComplete = ref(false)
const showCursor = ref(true)

let timeoutId = null

// recursively types one character at a time using settimeout
function typeNextChar(index) {
  if (index >= props.text.length) {
    isComplete.value = true
    emit('complete')
    return
  }

  displayedText.value = props.text.substring(0, index + 1)

  timeoutId = setTimeout(() => {
    typeNextChar(index + 1)
  }, props.speed)
}

onMounted(() => {
  // wait for the initial delay before starting the animation
  timeoutId = setTimeout(() => {
    typeNextChar(0)
  }, props.delay)
})

onUnmounted(() => {
  // clean up any pending timeouts to prevent memory leaks
  if (timeoutId) {
    clearTimeout(timeoutId)
  }
})
</script>

<style scoped>
.typing-text {
  display: inline;
}

.typed-content {
  white-space: pre-wrap;
}

.cursor {
  display: inline-block;
  margin-left: 1px;
  font-weight: 300;
  color: var(--color-accent);
}

.cursor--blink {
  animation: blink 1.06s step-end infinite;
}

@keyframes blink {
  0%, 100% {
    opacity: 1;
  }
  50% {
    opacity: 0;
  }
}
</style>
