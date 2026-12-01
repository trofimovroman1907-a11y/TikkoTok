<script setup>
import { ref, onMounted, onActivated } from 'vue'
import BridgeStatus from '../components/BridgeStatus.vue'
import { useRouter } from 'vue-router'
import { showToast } from 'vant'
import { getProfile, getUserVideos, getFavoriteVideos } from '../api'

const router = useRouter()
const user = ref(null)
const videos = ref([])
const favVideos = ref([])
const tab = ref('works')
const loggedIn = ref(false)

async function load() {
  loggedIn.value = !!localStorage.getItem('dy_token')
  if (!loggedIn.value) return
  try {
    user.value = await getProfile()
    videos.value = await getUserVideos(user.value.id)
    favVideos.value = await getFavoriteVideos()
  } catch (e) {
    loggedIn.value = false
  }
}
onMounted(load); onActivated(load)

function logout() {
  localStorage.removeItem('dy_token')
  loggedIn.value = false
  user.value = null
  showToast('Вы вышли')
}
function fmtCount(n) {
  if (n >= 10000) return (n / 10000).toFixed(1) + 'w'
  return String(n)
}
</script>

<template>
  <div class="mine-page">
    <div class="header">
      <van-icon name="setting-o" size="22" class="set-btn" />
      <div v-if="loggedIn && user" class="profile">
        <img class="avatar" :src="user.avatar || 'https://via.placeholder.com/80'" />
        <div class="nick">
          {{ user.nickname || user.username }}
          <span v-if="user.level" class="level-badge" :class="'lv-' + user.level">Lv.{{ user.level }} {{ user.level_title }}</span>
        </div>
        <div class="uid">ID: {{ user.username }}</div>
        <div class="bio" v-if="user.bio">{{ user.bio }}</div>
        <div class="stats">
          <span><b>{{ fmtCount(user.following_count) }}</b> Подписки</span>
          <span><b>{{ fmtCount(user.followers_count) }}</b> Подписчики</span>
          <span><b>{{ fmtCount(user.likes_count) }}</b> Лайки</span>
        </div>
        <BridgeStatus class="bridge-slot" />
      </div>
      <div v-else class="profile">
        <div class="avatar-placeholder" @click="router.push('/login')"><van-icon name="user-o" size="40" /></div>
        <div class="nick" @click="router.push('/login')">Войти в аккаунт</div>
      </div>
    </div>
    <div v-if="loggedIn" class="action-row">
      <button class="act" @click="router.push('/profile')">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round"><path d="M4 20h4l10-10a2.8 2.8 0 0 0-4-4L4 16z" /><path d="M13.5 6.5 17.5 10.5" /></svg>
        Изменить
      </button>
      <button class="act" @click="router.push('/upload')">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round"><rect x="4" y="4" width="16" height="16" rx="4" /><path d="M12 9v6M9 12h6" /></svg>
        Опубликовать
      </button>
      <button class="act" @click="router.push('/dm')">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round"><path d="M20.5 11.5a8 8 0 0 1-11.6 7.2L4 20l1.3-4.6a8 8 0 1 1 15.2-3.9z" /></svg>
        Сообщения
      </button>
      <button class="act" @click="router.push('/folders')">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round"><path d="M6 4h12a1 1 0 0 1 1 1v16l-7-4-7 4V5a1 1 0 0 1 1-1z" /></svg>
        Избранное
      </button>
    </div>
    <van-tabs v-model:active="tab" color="#fe2c55" title-active-color="#fff" title-inactive-color="rgba(248,248,252,.5)" v-if="loggedIn">
      <van-tab title="Работы" name="works">
        <div class="v-grid">
          <div v-for="v in videos" :key="v.id" class="v-item" @click="router.push('/feed')">
            <img class="v-cover" :src="v.cover_url" />
            <div class="v-title van-ellipsis">{{ v.title }}</div>
          </div>
          <van-empty v-if="!videos.length" description="Здесь появятся ваши работы" image="search" />
        </div>
      </van-tab>
      <van-tab title="Нравится" name="likes">
        <div class="v-grid">
          <div v-for="v in favVideos" :key="v.id" class="v-item" @click="router.push('/feed')">
            <img class="v-cover" :src="v.cover_url" />
            <div class="v-title van-ellipsis">{{ v.title }}</div>
          </div>
          <van-empty v-if="!favVideos.length" description="Вы пока ничего не лайкнули" image="search" />
        </div>
      </van-tab>
    </van-tabs>
    <div v-if="loggedIn" style="margin: 20px"><van-button block plain color="#666" @click="logout">Выйти</van-button></div>
  </div>
</template>

<style scoped>
.mine-page { height: 100vh; overflow-y: auto; background: #000; }
.header { background: #161616; padding: 50px 20px 20px; position: relative; }
.set-btn { position: absolute; top: 16px; right: 16px; color: #fff; }
.profile { display: flex; flex-direction: column; align-items: center; }
.avatar { width: 80px; height: 80px; border-radius: 50%; }
.avatar-placeholder { width: 80px; height: 80px; border-radius: 50%; background: #333; display: flex; align-items: center; justify-content: center; color: #666; }
.nick { color: #fff; font-size: 18px; font-weight: bold; margin-top: 10px; display: flex; align-items: center; justify-content: center; gap: 8px; }
.level-badge { font-size: 11px; font-weight: normal; padding: 2px 8px; border-radius: 10px; color: #fff; }
.lv-1 { background: #8d6e63; }
.lv-2 { background: #9e9e9e; }
.lv-3 { background: #ffc107; color: #333; }
.lv-4 { background: #00bcd4; }
.lv-5 { background: #9c27b0; }
.lv-6 { background: linear-gradient(90deg, #fe2c55, #ffaa00); }
.uid { color: #888; font-size: 12px; margin-top: 4px; }
.bio { color: #ccc; font-size: 13px; margin-top: 8px; text-align: center; }
.stats { display: flex; gap: 24px; margin-top: 14px; color: #999; font-size: 13px; }
.stats b { color: #fff; font-size: 17px; }
.action-row { display: flex; justify-content: center; gap: 12px; padding: 12px; background: #161616; }
.v-grid { display: grid; grid-template-columns: 1fr 1fr 1fr; gap: 4px; padding: 4px; background: #000; }
.v-item { background: #111; border-radius: 4px; overflow: hidden; }
.v-cover { width: 100%; aspect-ratio: 9/16; object-fit: cover; }
.v-title { color: #fff; font-size: 11px; padding: 4px; }
</style>

<style scoped>
/* TikkoTok profile skin */
.bridge-slot { margin-top: 14px; }
.mine-page { height: 100%; overflow-y: auto; background: transparent; padding-bottom: 96px; }
.header {
  position: relative;
  padding: 54px 20px 20px;
  background:
    radial-gradient(80% 120% at 50% -20%, rgba(254, 44, 85, 0.32), transparent 62%),
    radial-gradient(60% 90% at 95% 0%, rgba(37, 244, 238, 0.2), transparent 60%);
}
.set-btn { position: absolute; top: 18px; right: 18px; color: #fff; opacity: 0.85; }
.profile { display: flex; flex-direction: column; align-items: center; }
.avatar {
  width: 88px;
  height: 88px;
  border-radius: 50%;
  object-fit: cover;
  border: 2px solid rgba(255, 255, 255, 0.22);
  box-shadow: 0 0 0 4px rgba(254, 44, 85, 0.22), 0 16px 34px rgba(0, 0, 0, 0.55);
}
.avatar-placeholder {
  width: 88px;
  height: 88px;
  border-radius: 50%;
  background: linear-gradient(140deg, #23232e, #101018);
  border: 1px solid var(--tt-line);
  display: grid;
  place-items: center;
  color: var(--tt-muted);
}
.nick {
  margin-top: 12px;
  font-size: 19px;
  font-weight: 700;
  letter-spacing: -0.02em;
  color: #fff;
  display: flex;
  align-items: center;
  gap: 8px;
}
.level-badge { font-size: 10.5px; font-weight: 700; padding: 3px 8px; border-radius: 999px; color: #07070b; background: var(--tt-grad); }
.uid { margin-top: 4px; font-size: 12px; color: var(--tt-faint); }
.bio { margin-top: 10px; max-width: 300px; text-align: center; font-size: 13px; line-height: 1.45; color: var(--tt-muted); }
.stats { display: flex; gap: 10px; margin-top: 16px; }
.stats span {
  display: flex;
  flex-direction: column-reverse;
  align-items: center;
  gap: 2px;
  min-width: 76px;
  padding: 8px 12px;
  border-radius: 18px;
  background: rgba(255, 255, 255, 0.05);
  border: 1px solid var(--tt-line);
  font-size: 11px;
  color: var(--tt-faint);
  text-transform: lowercase;
}
.stats b { font-size: 16px; font-weight: 700; color: #fff; letter-spacing: -0.02em; }
.action-row {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 8px;
  padding: 2px 16px 16px;
  background: transparent;
}
.act {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 6px;
  padding: 12px 4px;
  border-radius: 18px;
  background: rgba(255, 255, 255, 0.05);
  border: 1px solid var(--tt-line);
  color: var(--tt-muted);
  font-size: 10.5px;
  font-weight: 600;
  transition: transform 0.15s ease, background 0.15s ease;
}
.act svg { width: 19px; height: 19px; stroke-width: 1.8; color: #fff; }
.act:active { transform: scale(0.96); background: rgba(255, 255, 255, 0.09); }
.mine-page :deep(.van-tabs) { background: transparent; }
.mine-page :deep(.van-tabs__nav) { background: transparent; }
.mine-page :deep(.van-tabs__wrap) { border-bottom: 1px solid var(--tt-line); }
.mine-page :deep(.van-tab) { font-size: 13.5px; }
.v-grid { display: grid; grid-template-columns: repeat(3, 1fr); gap: 3px; padding: 3px; background: transparent; }
.v-item { position: relative; border-radius: 10px; overflow: hidden; background: #111119; cursor: pointer; }
.v-cover { width: 100%; aspect-ratio: 9 / 16; object-fit: cover; }
.v-title {
  position: absolute;
  left: 0;
  right: 0;
  bottom: 0;
  padding: 10px 6px 5px;
  font-size: 10.5px;
  color: #fff;
  background: linear-gradient(180deg, transparent, rgba(0, 0, 0, 0.72));
}
.mine-page :deep(.van-button--plain) { border-color: var(--tt-line) !important; color: var(--tt-muted) !important; }
</style>
