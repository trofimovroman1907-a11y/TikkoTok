<script setup>
import { ref, computed, onMounted, onActivated } from 'vue'
import { useRouter } from 'vue-router'
import { showToast, showSuccessToast } from 'vant'
import { getNotifications, getNotificationCounts, markNotificationsRead } from '../api'
import { setUnreadTotal } from '../utils/notifyStore'

const router = useRouter()
const loggedIn = ref(false)
const counts = ref({ like: 0, comment: 0, follow: 0, system: 0 })
const activeType = ref('')
const list = ref([])
const loading = ref(false)

const tabs = [
  { key: 'like', icon: 'like-o', label: 'лайк', color: '#fe2c55' },
  { key: 'comment', icon: 'comment-o', label: 'Комментарии', color: '#25f4ee' },
  { key: 'follow', icon: 'friends-o', label: 'Новые подписчики', color: '#ffc107' },
  { key: 'system', icon: 'envelop-o', label: 'Система', color: '#1989fa' },
]

// Total unread across all types — drives the App tab bar badge.
const unreadTotal = computed(() =>
  Object.values(counts.value).reduce((a, b) => a + (Number(b) || 0), 0)
)
function syncBadge() {
  setUnreadTotal(unreadTotal.value)
}

async function load() {
  loggedIn.value = !!localStorage.getItem('dy_token')
  if (!loggedIn.value) { setUnreadTotal(0); return }
  try {
    counts.value = await getNotificationCounts()
    syncBadge()
    // Feature: Звук уведомлений — beep if the toggle is on and new notifications arrived.
    maybePlayNotifySound()
    await loadList(activeType.value)
  } catch (e) {
    // silent
  }
}

async function loadList(type) {
  activeType.value = type
  loading.value = true
  try {
    list.value = await getNotifications(type || undefined)
  } catch (e) {
    list.value = []
  } finally {
    loading.value = false
  }
}

async function readAll() {
  try {
    await markNotificationsRead()
    counts.value = { like: 0, comment: 0, follow: 0, system: 0 }
    list.value = list.value.map((n) => ({ ...n, is_read: 1 }))
    syncBadge()
    showSuccessToast('Все отмечено прочитанным')
  } catch (e) {
    showToast('Что-то пошло не так')
  }
}

// ===================== Feature: Отметить прочитанным (mark visible as read) =====================
// Marks the currently visible list items as read without a network round-trip
// affecting the counts object beyond what readAll already covers. Mirrors
// readAll behaviour but is triggered by the floating action button.
async function quickRead() {
  if (!list.value.some((n) => !n.is_read)) { showToast('Нет непрочитанных'); return }
  try {
    await markNotificationsRead()
    counts.value = { like: 0, comment: 0, follow: 0, system: 0 }
    list.value = list.value.map((n) => ({ ...n, is_read: 1 }))
    syncBadge()
    showSuccessToast('Отметить прочитанным')
  } catch (e) {
    showToast('Что-то пошло не так')
  }
}

// ===================== Feature: swipe-to-delete =====================
// Removes a notification from the local list (client-side) when the user
// swipes left and taps delete.
function removeNotify(n) {
  list.value = list.value.filter((x) => x.id !== n.id)
  // If it was unread, decrement the badge so counts stay consistent.
  if (!n.is_read && counts.value[n.type] != null) {
    counts.value[n.type] = Math.max(0, (counts.value[n.type] || 0) - 1)
    syncBadge()
  }
  showToast('Удалено')
}

// ===================== Feature: Удаление пачкой (batch delete) =====================
// A "Управление" mode toggle. When ON, each notification shows a checkbox and the
// swipe cells are disabled; a bottom action bar with a "Выбрать всё"/"Удалить выбранные" pair
// appears. Selecting rows and tapping Удалить выбранные removes them all client-side and
// keeps the unread badge in sync. selectedIds holds the checked notification ids.
const manageMode = ref(false)
const selectedIds = ref(new Set())

// enterManage / exitManage toggle the batch-delete mode. Entering clears any
// prior selection; exiting always clears so a re-entry starts fresh.
function enterManage() {
  manageMode.value = true
  selectedIds.value = new Set()
}
function exitManage() {
  manageMode.value = false
  selectedIds.value = new Set()
}

// toggleSelect checks/unchecks a single notification by id.
function toggleSelect(n) {
  const next = new Set(selectedIds.value)
  if (next.has(n.id)) next.delete(n.id)
  else next.add(n.id)
  selectedIds.value = next
}

// selectAll checks every visible notification; if all are already checked it
// clears the selection instead (toggle behaviour).
const allSelected = computed(() =>
  filteredList.value.length > 0 &&
  filteredList.value.every((n) => selectedIds.value.has(n.id))
)
function selectAll() {
  if (allSelected.value) {
    selectedIds.value = new Set()
    return
  }
  selectedIds.value = new Set(filteredList.value.map((n) => n.id))
}

// selectedCount — how many rows are currently checked (drives the button label).
const selectedCount = computed(() => selectedIds.value.size)

// deleteSelected removes every checked notification client-side and adjusts the
// unread counts for any that were unread, then exits manage mode.
function deleteSelected() {
  if (!selectedIds.value.size) { showToast('Выберите сообщения'); return }
  const ids = selectedIds.value
  // Tally unread removals per type so the badge stays consistent.
  let unreadByType = {}
  list.value.forEach((n) => {
    if (ids.has(n.id) && !n.is_read && n.type) {
      unreadByType[n.type] = (unreadByType[n.type] || 0) + 1
    }
  })
  list.value = list.value.filter((n) => !ids.has(n.id))
  Object.keys(unreadByType).forEach((type) => {
    if (counts.value[type] != null) {
      counts.value[type] = Math.max(0, (counts.value[type] || 0) - unreadByType[type])
    }
  })
  syncBadge()
  showToast('Удалено' + ids.size + '')
  exitManage()
}

function descOf(n) {
  if (n.type === 'like') return 'лайкнул(а) вашу работу'
  if (n.type === 'comment') return n.content
  if (n.type === 'follow') return 'подписался(ась) на вас'
  return n.content
}
function timeOf(t) {
  try {
    const d = new Date(t.replace(' ', 'T') + 'Z')
    const diff = (Date.now() - d.getTime()) / 1000
    if (diff < 60) return 'только что'
    if (diff < 3600) return Math.floor(diff / 60) + 'мин назад'
    if (diff < 86400) return Math.floor(diff / 3600) + 'ч назад'
    return Math.floor(diff / 86400) + 'дн назад'
  } catch {
    return ''
  }
}

// ===================== Feature: По датам (group by date) =====================
// Buckets the current list into сегодня / вчера / Ранее so the UI can render
// section headers. Falls back gracefully when created_at is missing.
function dateBucket(t) {
  if (!t) return 'Ранее'
  const d = new Date(t.replace(' ', 'T') + 'Z')
  if (isNaN(d.getTime())) return 'Ранее'
  const now = new Date()
  const startOfToday = new Date(Date.UTC(now.getUTCFullYear(), now.getUTCMonth(), now.getUTCDate()))
  const dayMs = 86400000
  const diffDays = Math.floor((startOfToday.getTime() - d.getTime()) / dayMs)
  if (diffDays <= 0) return 'сегодня'
  if (diffDays === 1) return 'вчера'
  return 'Ранее'
}

const grouped = computed(() => {
  const order = ['сегодня', 'вчера', 'Ранее']
  const map = { сегодня: [], вчера: [], Ранее: [] }
  for (const n of filteredList.value) {
    const b = dateBucket(n.created_at)
    ;(map[b] || (map[b] = [])).push(n)
  }
  return order
    .filter((k) => map[k] && map[k].length)
    .map((k) => ({ label: k, items: map[k] }))
})

// ===================== Feature: Фильтр по дате (date range filter) =====================
// A dropdown next to the list header that filters the notifications by age.
// Options: Всё (no filter) / сегодня (<= 1 day) / За 3 дня (<= 3 days). The chosen
// range applies on top of the existing type filter, so it only narrows the
// currently-loaded list. 'all' shows everything (including future-dated items);
// 'today' and 'three' compute the cutoff from the start of the current UTC day.
const DATE_FILTERS = [
  { key: 'all', label: 'Всё' },
  { key: 'today', label: 'сегодня' },
  { key: 'three', label: 'За 3 дня' },
]
const dateFilter = ref('all')
const showDateFilter = ref(false) // dropdown menu visibility

// cutoffMsFor returns the timestamp (ms) before which a notification is filtered
// out for the given range. Returns 0 for 'all' so nothing is excluded.
function cutoffMsFor(key) {
  if (key === 'all') return 0
  const days = key === 'today' ? 1 : 3
  const now = new Date()
  const startOfToday = Date.UTC(now.getUTCFullYear(), now.getUTCMonth(), now.getUTCDate())
  return startOfToday - days * 86400000 + 1
}

// filteredList narrows the loaded list by the selected date range. Items without
// a parseable created_at are kept only under the 'all' range.
const filteredList = computed(() => {
  const cutoff = cutoffMsFor(dateFilter.value)
  if (!cutoff) return list.value
  return list.value.filter((n) => {
    if (!n.created_at) return false
    const d = new Date(String(n.created_at).replace(' ', 'T') + 'Z')
    const t = d.getTime()
    if (isNaN(t)) return false
    return t >= cutoff
  })
})

// pickDateFilter applies a range from the dropdown, closes the menu, and toasts
// the selection (except 'all' which is the silent default).
function pickDateFilter(key) {
  dateFilter.value = key
  showDateFilter.value = false
  if (key !== 'all') {
    const opt = DATE_FILTERS.find((f) => f.key === key)
    if (opt) showToast('Отфильтровано: ' + opt.label)
  }
}

// ===================== Feature: Notification sound (Звук уведомлений) =====================
// A 🔔 toggle in the nav bar enables/disables a short beep (Web Audio API) that
// plays when new notifications are detected on load. The preference persists in
// localStorage 'dy_notify_sound' (default off, since autoplaying audio is
// intrusive). We track the total unread count we've already seen so the beep
// only fires when the count *increases*, not on the first load.
const NOTIFY_SOUND_KEY = 'dy_notify_sound'
const soundEnabled = ref(false)
let lastSeenUnread = null    // total unread count we've already beeped for
let audioCtx = null          // lazily-created Web Audio context

function loadNotifySoundPref() {
  try {
    soundEnabled.value = localStorage.getItem(NOTIFY_SOUND_KEY) === '1'
  } catch (e) {
    soundEnabled.value = false
  }
}

function toggleNotifySound() {
  soundEnabled.value = !soundEnabled.value
  try {
    localStorage.setItem(NOTIFY_SOUND_KEY, soundEnabled.value ? '1' : '0')
  } catch (e) {
    // localStorage may be unavailable — ignore.
  }
  if (soundEnabled.value) {
    // Play a sample beep immediately so the user knows what it sounds like, and
    // to satisfy the user-gesture requirement for AudioContext creation.
    playNotifyBeep()
    showToast('Звук уведомлений включён')
  } else {
    showToast('Звук уведомлений выключен')
  }
}

// playNotifyBeep plays a short two-tone ascending beep via the Web Audio API.
// The AudioContext is created lazily on first use (and resumed if suspended).
function playNotifyBeep() {
  try {
    if (!audioCtx) {
      const AC = window.AudioContext || window.webkitAudioContext
      if (!AC) return
      audioCtx = new AC()
    }
    if (audioCtx.state === 'suspended') audioCtx.resume()
    const now = audioCtx.currentTime
    // Two short oscillator beeps (880Hz then 1320Hz) for a pleasant "ding-dong".
    const tones = [{ f: 880, t: 0 }, { f: 1320, t: 0.12 }]
    tones.forEach(({ f, t }) => {
      const osc = audioCtx.createOscillator()
      const gain = audioCtx.createGain()
      osc.type = 'sine'
      osc.frequency.value = f
      // Envelope: quick attack, gentle decay, no click.
      gain.gain.setValueAtTime(0, now + t)
      gain.gain.linearRampToValueAtTime(0.18, now + t + 0.02)
      gain.gain.exponentialRampToValueAtTime(0.001, now + t + 0.22)
      osc.connect(gain)
      gain.connect(audioCtx.destination)
      osc.start(now + t)
      osc.stop(now + t + 0.24)
    })
  } catch (e) {
    // Web Audio may be unavailable (e.g. older browsers) — fail silently.
  }
}

// maybePlayNotifySound fires the beep if the toggle is on AND the total unread
// count increased since the last check. On the very first load we just record
// the baseline so we don't beep for already-existing notifications.
function maybePlayNotifySound() {
  if (!soundEnabled.value) {
    lastSeenUnread = unreadTotal.value
    return
  }
  const total = unreadTotal.value
  if (lastSeenUnread === null) {
    lastSeenUnread = total
    return
  }
  if (total > lastSeenUnread) {
    playNotifyBeep()
  }
  lastSeenUnread = total
}

// Restore the saved sound preference on mount, before the first load() runs.
loadNotifySoundPref()

onMounted(load)
onActivated(load)
</script>

<template>
  <div class="msg-page">
    <van-nav-bar title="Сообщения">
      <template #right>
        <!-- ===================== Feature: Звук уведомлений (notification sound) =====================
             🔔 toggle enables/disables a Web Audio beep when new notifications load.
             The preference persists in localStorage 'dy_notify_sound'. -->
        <span
          v-if="loggedIn"
          class="notify-sound-btn"
          :class="{ on: soundEnabled }"
          @click="toggleNotifySound"
        >{{ soundEnabled ? '🔔' : '🔕' }}</span>
        <!-- ===================== Feature: Удаление пачкой (batch delete) =====================
             "Управление"/"Готово" toggle enters/exits batch-delete mode. -->
        <span
          v-if="loggedIn && list.length"
          class="manage-btn"
          @click="manageMode ? exitManage() : enterManage()"
        >{{ manageMode ? 'Готово' : 'Управление' }}</span>
        <span v-if="loggedIn && !manageMode" style="color: #fe2c55; font-size: 13px" @click="readAll">Прочитано</span>
      </template>
    </van-nav-bar>
    <div v-if="!loggedIn" class="login-hint">
      <van-icon name="comment-o" size="48" color="#333" />
      <p>Войдите, чтобы смотреть сообщения</p>
      <van-button round color="#fe2c55" @click="router.push('/login')">Войти</van-button>
    </div>
    <div v-else>
      <div class="msg-grid">
        <div v-for="t in tabs" :key="t.key" class="msg-item" @click="loadList(t.key)">
          <div class="mi-icon" :style="{ background: t.color }">
            <van-icon :name="t.icon" size="22" color="#fff" />
            <span v-if="counts[t.key]" class="badge">{{ counts[t.key] }}</span>
          </div>
          <span>{{ t.label }}</span>
        </div>
      </div>
      <div class="list-head">
        <span v-if="activeType">{{ tabs.find((t) => t.key === activeType)?.label }}Уведомления</span>
        <span v-else>Все уведомления</span>
        <span class="list-head-right">
          <span class="filter-all" v-if="activeType" @click="loadList('')">Смотреть все ›</span>
          <!-- ===================== Feature: Фильтр по дате (date range filter) =====================
               Dropdown trigger. Clicking toggles the menu; the active label updates. -->
          <span class="date-filter" @click="showDateFilter = !showDateFilter">
            <span class="df-label">{{ DATE_FILTERS.find((f) => f.key === dateFilter)?.label }}</span>
            <van-icon name="arrow-down" size="10" />
          </span>
        </span>
      </div>
      <!-- ===================== Feature: Фильтр по дате (date range filter) =====================
           Dropdown menu anchored under the list header. One option per range. -->
      <div v-if="showDateFilter" class="date-filter-menu" @click.self="showDateFilter = false">
        <div class="df-menu-inner">
          <div
            v-for="f in DATE_FILTERS"
            :key="f.key"
            class="df-opt"
            :class="{ active: dateFilter === f.key }"
            @click="pickDateFilter(f.key)"
          >{{ f.label }}</div>
        </div>
      </div>
      <div v-if="loading" class="loading"><van-loading color="#fe2c55" /></div>
      <div v-else-if="!filteredList.length" class="empty">
        <van-icon name="comment-o" size="40" color="#333" />
        <p>Пока нет сообщений</p>
      </div>
      <div v-else class="notify-list">
        <!-- ===================== Feature: По датам (group by date) ===================== -->
        <div v-for="g in grouped" :key="g.label" class="date-group">
          <div class="date-head">{{ g.label }}</div>
          <!-- ===================== Feature: swipe-to-delete =====================
               Disabled while in batch-delete (manage) mode; there the row shows a
               checkbox instead and tapping the row toggles selection. -->
          <van-swipe-cell v-for="n in g.items" :key="n.id" :disabled="manageMode">
            <div
              class="notify-item"
              :class="{ unread: !n.is_read, selected: manageMode && selectedIds.has(n.id) }"
              @click="manageMode ? toggleSelect(n) : null"
            >
              <!-- ===================== Feature: Удаление пачкой (batch checkbox) =====================
                   A circular checkbox replaces the swipe affordance in manage mode. -->
              <span
                v-if="manageMode"
                class="n-check"
                :class="{ checked: selectedIds.has(n.id) }"
              >{{ selectedIds.has(n.id) ? '✓' : '' }}</span>
              <img class="n-avatar" :src="n.actor_avatar || 'https://via.placeholder.com/40'" />
              <div class="n-body">
                <div class="n-user">{{ n.actor_name }} <small>{{ descOf(n) }}</small></div>
                <div class="n-time">{{ timeOf(n.created_at) }}</div>
              </div>
              <van-icon v-if="n.type === 'like'" name="like" color="#fe2c55" size="20" />
              <van-icon v-else-if="n.type === 'comment'" name="comment-o" color="#25f4ee" size="20" />
              <van-icon v-else-if="n.type === 'follow'" name="friends-o" color="#ffc107" size="20" />
            </div>
            <template #right>
              <van-button square type="danger" text="Удалить" class="del-btn" @click="removeNotify(n)" />
            </template>
          </van-swipe-cell>
        </div>
      </div>
    </div>

    <!-- ===================== Feature: Отметить прочитанным floating action button ===================== -->
    <div v-if="loggedIn && list.length" class="fab-read" @click="quickRead">
      <van-icon name="success" size="22" color="#fff" />
      <span>Отметить прочитанным</span>
    </div>

    <!-- ===================== Feature: Удаление пачкой (batch action bar) =====================
         Fixed bottom bar shown only in manage mode. Выбрать всё toggles all visible rows;
         Удалить выбранные removes the checked notifications. -->
    <div v-if="manageMode" class="batch-bar">
      <span class="bb-select-all" @click="selectAll">{{ allSelected ? 'Снять выбор' : 'Выбрать всё' }}</span>
      <span class="bb-count">Выбрано {{ selectedCount }} шт</span>
      <van-button
        round
        color="#fe2c55"
        size="small"
        :disabled="!selectedCount"
        class="bb-delete"
        @click="deleteSelected"
      >Удалить выбранные</van-button>
    </div>
  </div>
</template>

<style scoped>
.msg-page { height: 100vh; overflow-y: auto; background: #000; position: relative; }
.login-hint, .empty { text-align: center; padding: 80px 20px; color: #666; }
.login-hint p, .empty p { margin: 12px 0 16px; font-size: 14px; }
.msg-grid { display: grid; grid-template-columns: repeat(4, 1fr); padding: 20px 0; background: #161616; }
.msg-item { display: flex; flex-direction: column; align-items: center; gap: 6px; color: #fff; font-size: 12px; }
.mi-icon { width: 50px; height: 50px; border-radius: 50%; display: flex; align-items: center; justify-content: center; position: relative; }
.badge { position: absolute; top: -2px; right: -2px; background: #fff; color: #fe2c55; font-size: 10px; min-width: 16px; height: 16px; line-height: 16px; border-radius: 8px; padding: 0 4px; }
.list-head { display: flex; justify-content: space-between; align-items: center; padding: 12px 16px; color: #888; font-size: 13px; background: #161616; }
.list-head-right { display: flex; align-items: center; gap: 12px; }
.filter-all { color: #fe2c55; }

/* ===================== Feature: Фильтр по дате (date range filter) =====================
   A small inline dropdown trigger in the list header. The menu is a
   position:absolute card anchored under the trigger; the overlay div closes it. */
.date-filter {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  color: #25f4ee;
  font-size: 12px;
  padding: 3px 9px;
  border: 1px solid rgba(37, 244, 238, 0.4);
  border-radius: 12px;
  background: rgba(37, 244, 238, 0.1);
  cursor: pointer;
  user-select: none;
  transition: background 0.15s, border-color 0.15s;
}
.date-filter:active { background: rgba(37, 244, 238, 0.25); }
.df-label { white-space: nowrap; }
.date-filter-menu {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  z-index: 30;
  background: rgba(0, 0, 0, 0.3);
}
.df-menu-inner {
  position: absolute;
  top: 92px;
  right: 14px;
  min-width: 120px;
  background: #1c1c1c;
  border: 1px solid #2a2a2a;
  border-radius: 12px;
  overflow: hidden;
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.5);
}
.df-opt {
  padding: 11px 18px;
  color: #ddd;
  font-size: 13px;
  cursor: pointer;
  user-select: none;
  border-bottom: 1px solid #232323;
  transition: background 0.15s;
}
.df-opt:last-child { border-bottom: none; }
.df-opt:active { background: #262626; }
.df-opt.active { color: #fe2c55; font-weight: 600; }
.loading { text-align: center; padding: 40px; }
.date-group { background: #000; }
.date-head { color: #999; font-size: 12px; padding: 10px 16px 4px; background: #000; }
.notify-item { display: flex; align-items: center; gap: 10px; padding: 12px 16px; border-bottom: 1px solid #1a1a1a; background: #000; }
.notify-item.unread { background: #1a0a0a; }
.n-avatar { width: 40px; height: 40px; border-radius: 50%; flex-shrink: 0; }
.n-body { flex: 1; min-width: 0; }
.n-user { color: #fff; font-size: 14px; }
.n-user small { color: #999; font-size: 13px; margin-left: 4px; }
.n-time { color: #555; font-size: 11px; margin-top: 2px; }
.del-btn { height: 100%; }

/* ===================== Feature: Отметить прочитанным floating action button ===================== */
.fab-read {
  position: fixed; bottom: 80px; right: 16px; z-index: 20;
  display: flex; flex-direction: column; align-items: center; gap: 2px;
  background: linear-gradient(135deg, #fe2c55, #ff6b9d);
  color: #fff; font-size: 11px; font-weight: bold;
  padding: 10px 12px; border-radius: 28px;
  box-shadow: 0 4px 16px rgba(254,44,85,0.45); cursor: pointer;
  transition: transform 0.15s ease;
}
.fab-read:active { transform: scale(0.92); }

/* ===================== Feature: Звук уведомлений (notification sound) =====================
   The 🔔/🔕 toggle in the nav bar. When on it takes the theme accent color and a
   subtle pulse so the user can see at a glance that sound is enabled. */
.notify-sound-btn {
  font-size: 18px;
  line-height: 1;
  cursor: pointer;
  user-select: none;
  margin-right: 14px;
  filter: grayscale(0.6);
  opacity: 0.7;
  transition: opacity 0.15s, filter 0.15s;
}
.notify-sound-btn.on {
  filter: none;
  opacity: 1;
  animation: notifyBellRing 1.8s ease-in-out infinite;
}
@keyframes notifyBellRing {
  0%, 70%, 100% { transform: rotate(0); }
  75% { transform: rotate(12deg); }
  80% { transform: rotate(-10deg); }
  85% { transform: rotate(6deg); }
  90% { transform: rotate(-4deg); }
}

/* ===================== Feature: Удаление пачкой (batch delete) =====================
   The "Управление"/"Готово" toggle in the nav bar. */
.manage-btn {
  color: #25f4ee;
  font-size: 13px;
  cursor: pointer;
  user-select: none;
  margin-right: 12px;
}
/* Circular checkbox shown on each row in manage mode. */
.n-check {
  width: 22px;
  height: 22px;
  flex-shrink: 0;
  border-radius: 50%;
  border: 2px solid #555;
  background: transparent;
  color: #fff;
  font-size: 13px;
  font-weight: bold;
  display: flex;
  align-items: center;
  justify-content: center;
  box-sizing: border-box;
  transition: background 0.15s, border-color 0.15s;
}
.n-check.checked {
  background: #fe2c55;
  border-color: #fe2c55;
}
/* A subtle highlight on a checked row so the selection is obvious. */
.notify-item.selected { background: rgba(254, 44, 85, 0.12) !important; }

/* Fixed bottom action bar for batch mode. */
.batch-bar {
  position: fixed;
  left: 0;
  right: 0;
  bottom: 0;
  z-index: 50;
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 16px calc(12px + env(safe-area-inset-bottom));
  background: #161616;
  border-top: 1px solid #2a2a2a;
  box-shadow: 0 -4px 16px rgba(0, 0, 0, 0.5);
}
.bb-select-all { color: #fff; font-size: 14px; cursor: pointer; user-select: none; }
.bb-count { color: #888; font-size: 12px; flex: 1; }
.bb-delete { flex-shrink: 0; }
</style>

<style scoped>
/* TikkoTok inbox skin */
.msg-page {
  height: 100%;
  overflow-y: auto;
  padding-bottom: 96px;
  background: radial-gradient(70% 40% at 88% -6%, rgba(37, 244, 238, 0.12), transparent 60%);
}
.msg-grid { display: grid; grid-template-columns: repeat(2, 1fr); gap: 10px; padding: 12px 16px; }
.msg-item, .notify-item, .date-group, .batch-bar, .date-filter, .fab-read, .login-hint {
  border-radius: 20px !important;
  border: 1px solid var(--tt-line) !important;
  background: rgba(255, 255, 255, 0.05) !important;
  backdrop-filter: blur(14px);
}
.msg-item { padding: 14px; }
.notify-item { padding: 12px 14px; margin: 0 16px 10px; }
.mi-icon { border-radius: 14px; background: var(--tt-grad-soft); }
.n-avatar { border-radius: 50%; }
.list-head { padding: 18px 18px 10px; font-size: 17px; font-weight: 750; letter-spacing: -0.02em; }
.fab-read { background: var(--tt-grad) !important; color: #fff !important; border: none !important; font-weight: 700; }
.manage-btn, .notify-sound-btn { border-radius: 999px; border: 1px solid var(--tt-line); background: rgba(255,255,255,.05); padding: 6px 12px; }
</style>
