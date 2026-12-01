<script setup>
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { showToast, showSuccessToast } from 'vant'
import { login, register } from '../api'

const route = useRoute()
const router = useRouter()
const mode = ref('login')
const username = ref('admin')
const password = ref('admin123')
const nickname = ref('')

async function submit() {
  if (!username.value || !password.value) { showToast('Введите логин и пароль'); return }
  try {
    const res = mode.value === 'login' ? await login(username.value, password.value) : await register({ username: username.value, password: password.value, nickname: nickname.value })
    localStorage.setItem('dy_token', res.token)
    showSuccessToast(mode.value === 'login' ? 'Вы вошли' : 'Аккаунт создан')
    router.replace(route.query.redirect || '/mine')
  } catch (e) { showToast(e.response?.data?.error || 'Что-то пошло не так') }
}
</script>

<template>
  <div class="login-page">
    <van-icon name="arrow-left" size="22" class="back" @click="router.back()" />
    <div class="logo">
      <div class="logo-mark">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round">
          <path d="M14 4v9.2a3.8 3.8 0 1 1-3.2-3.75" />
          <path d="M14 4c.6 2.6 2.4 4 4.8 4.2" />
        </svg>
      </div>
    </div>
    <h2 class="title">{{ mode === 'login' ? 'Вход в TikkoTok' : 'Регистрация' }}</h2>
    <div class="form">
      <van-cell-group inset style="background: #161616">
        <van-field v-model="username" placeholder="@логин" clearable />
        <van-field v-model="password" type="password" placeholder="Пароль" clearable />
        <van-field v-if="mode === 'register'" v-model="nickname" placeholder="Имя" clearable />
      </van-cell-group>
      <div style="margin: 20px"><van-button block round color="#fe2c55" @click="submit">{{ mode === 'login' ? 'Войти' : 'Создать аккаунт' }}</van-button></div>
      <div class="switch" @click="mode = mode === 'login' ? 'register' : 'login'">{{ mode === 'login' ? 'Нет аккаунта? Зарегистрироваться' : 'Уже есть аккаунт? Войти' }}</div>
      <div class="hint">Демо-аккаунт: admin / admin123</div>
    </div>
  </div>
</template>

<style scoped>
.login-page { min-height: 100vh; background: #000; padding-top: 60px; }
.back { position: absolute; top: 16px; left: 16px; color: #fff; }
.logo { text-align: center; }
.title { text-align: center; color: #fff; margin: 16px 0 30px; }
.login-page :deep(.van-cell) { background: #161616 !important; }
.login-page :deep(input) { color: #fff !important; }
.switch { text-align: center; color: #fe2c55; font-size: 14px; }
.hint { text-align: center; color: #666; font-size: 12px; margin-top: 16px; }
</style>

<style scoped>
.login-page {
  min-height: 100%;
  height: 100%;
  overflow-y: auto;
  background:
    radial-gradient(70% 50% at 20% 0%, rgba(37, 244, 238, 0.18), transparent 60%),
    radial-gradient(70% 50% at 85% 4%, rgba(254, 44, 85, 0.22), transparent 60%);
  padding: 26px 22px 40px;
}
.back { position: absolute; top: 20px; left: 18px; color: #fff; opacity: 0.85; }
.logo { display: flex; justify-content: center; margin-top: 56px; }
.logo-mark {
  width: 76px;
  height: 76px;
  border-radius: 24px;
  display: grid;
  place-items: center;
  background: var(--tt-grad);
  box-shadow: 0 18px 44px rgba(254, 44, 85, 0.32), 0 0 0 1px rgba(255, 255, 255, 0.18) inset;
}
.logo-mark svg { width: 40px; height: 40px; stroke: #08080c; stroke-width: 1.9; }
.title { margin: 22px 0 26px; text-align: center; font-size: 23px; font-weight: 750; letter-spacing: -0.03em; color: #fff; }
.form { max-width: 340px; margin: 0 auto; }
.login-page :deep(.van-cell-group) { background: rgba(255, 255, 255, 0.05) !important; border: 1px solid var(--tt-line); border-radius: 20px; overflow: hidden; }
.login-page :deep(.van-cell) { background: transparent !important; padding: 14px 16px; }
.login-page :deep(.van-cell::after) { border-color: var(--tt-line); }
.login-page :deep(input) { color: #fff !important; font-size: 14.5px; }
.login-page :deep(.van-button) { height: 50px; font-size: 15px; border-radius: 16px; }
.switch { margin-top: 18px; text-align: center; color: var(--tt-cyan); font-size: 13px; font-weight: 600; }
.hint { margin-top: 26px; text-align: center; font-size: 12px; color: var(--tt-faint); }
</style>
