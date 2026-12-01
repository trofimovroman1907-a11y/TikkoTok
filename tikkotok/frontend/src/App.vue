<script setup>
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { unreadTotal } from './utils/notifyStore'

const route = useRoute()
const router = useRouter()

// The fork drops the upstream six-tab bar (Live was a Chinese-only surface) for
// TikTok's five-slot layout with a floating create button in the middle.
const tabs = [
  { name: 'feed', label: 'Главная', icon: 'home' },
  { name: 'discover', label: 'Поиск', icon: 'search' },
  { name: 'upload', label: 'Создать', icon: 'plus' },
  { name: 'messages', label: 'Чаты', icon: 'chat' },
  { name: 'mine', label: 'Профиль', icon: 'user' },
]

const showTabbar = computed(() => tabs.some((t) => t.name === route.name))
const activeName = computed(() => route.name)

function go(name) {
  if (name === 'upload' && !localStorage.getItem('dy_token')) {
    router.push({ name: 'login', query: { redirect: '/upload' } })
    return
  }
  router.push({ name })
}
</script>

<template>
  <div class="app-wrap">
    <router-view v-slot="{ Component }">
      <keep-alive include="Discover,Messages">
        <component :is="Component" />
      </keep-alive>
    </router-view>

    <nav v-if="showTabbar" class="tt-tabbar">
      <button
        v-for="t in tabs"
        :key="t.name"
        class="tt-tab"
        :class="[{ active: activeName === t.name }, t.icon === 'plus' ? 'tt-tab-create' : '']"
        @click="go(t.name)"
      >
        <template v-if="t.icon === 'plus'">
          <span class="tt-create-btn">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-linecap="round">
              <path d="M12 5v14M5 12h14" />
            </svg>
          </span>
          <span>{{ t.label }}</span>
        </template>

        <template v-else>
          <svg
            v-if="t.icon === 'home'"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-linecap="round"
            stroke-linejoin="round"
          >
            <path d="M4 10.5 12 4l8 6.5V19a1.5 1.5 0 0 1-1.5 1.5h-13A1.5 1.5 0 0 1 4 19z" />
          </svg>
          <svg
            v-else-if="t.icon === 'search'"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-linecap="round"
          >
            <circle cx="11" cy="11" r="6.5" />
            <path d="m16 16 4 4" />
          </svg>
          <svg
            v-else-if="t.icon === 'chat'"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-linecap="round"
            stroke-linejoin="round"
          >
            <path d="M20 12a8 8 0 1 1-3.2-6.4" />
            <path d="M20 4v4.5h-4.5" />
          </svg>
          <svg
            v-else
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-linecap="round"
            stroke-linejoin="round"
          >
            <circle cx="12" cy="8.5" r="3.6" />
            <path d="M4.8 20c.7-3.6 3.7-5.6 7.2-5.6s6.5 2 7.2 5.6" />
          </svg>

          <span>{{ t.label }}</span>
          <span v-if="t.name === 'messages' && unreadTotal > 0" class="tt-tab-badge">
            {{ unreadTotal > 99 ? '99+' : unreadTotal }}
          </span>
        </template>
      </button>
    </nav>
  </div>
</template>
