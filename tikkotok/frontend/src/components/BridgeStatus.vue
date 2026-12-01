<script setup>
import { onMounted, ref } from 'vue'

// Tiny status pill: shows whether the Go server can reach the real TikTok API
// from this host. It never fakes success — offline hosts say so.
const state = ref({ loading: true, reachable: false, upstream: 'tiktok.com', error: '' })

onMounted(async () => {
  try {
    const res = await fetch('/api/v1/bridge/status')
    const data = await res.json()
    state.value = { loading: false, ...data }
  } catch (err) {
    state.value = { loading: false, reachable: false, upstream: 'tiktok.com', error: String(err) }
  }
})
</script>

<template>
  <div class="bridge" :class="{ online: state.reachable }" :title="state.error || state.upstream">
    <span class="dot"></span>
    <span class="label">TikTok API</span>
    <span class="value">{{ state.loading ? 'проверяем…' : state.reachable ? 'онлайн' : 'нет доступа' }}</span>
  </div>
</template>

<style scoped>
.bridge {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  padding: 7px 12px;
  border-radius: 999px;
  background: rgba(255, 255, 255, 0.05);
  border: 1px solid var(--tt-line);
  font-size: 10.5px;
  font-weight: 600;
  color: var(--tt-muted);
}
.dot { width: 7px; height: 7px; border-radius: 50%; background: #ff9f43; box-shadow: 0 0 8px rgba(255, 159, 67, 0.7); }
.bridge.online .dot { background: #2ee6a8; box-shadow: 0 0 8px rgba(46, 230, 168, 0.8); }
.label { color: var(--tt-faint); letter-spacing: 0.02em; text-transform: uppercase; font-size: 9px; }
.value { color: #fff; }
</style>
