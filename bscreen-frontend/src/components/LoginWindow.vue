<template>
  <div class="login-window">
    <form v-if="page === 'login'" class="panel" @submit.prevent="handleLogin">
      <h1>登录</h1>
      <input v-model="username" type="text" placeholder="用户名" />
      <input v-model="password" type="password" placeholder="密码" />
      <button type="submit">登录</button>
      <button type="button" class="link" @click="switchPage('register')">没有账号？点击注册</button>
    </form>

    <form v-else class="panel" @submit.prevent="handleRegister">
      <h1>注册</h1>
      <input v-model="username" type="text" placeholder="用户名" />
      <input v-model="password" type="password" placeholder="密码" />
      <input v-model="confirmPassword" type="password" placeholder="确认密码" />
      <p v-if="registerError" class="error">{{ registerError }}</p>
      <button type="submit">注册</button>
      <button type="button" class="link" @click="switchPage('login')">已有账号？点击登录</button>
    </form>
  </div>
</template>

<script lang="ts" setup>
import { ref } from 'vue'

const emit = defineEmits<{
  (e: 'logged-in', username: string): void
}>()

// login：登录页；register：注册页。两个页面在同一个窗口里原地切换。
const page = ref<'login' | 'register'>('login')

const username = ref('')
const password = ref('')
const confirmPassword = ref('')
const registerError = ref('')

function switchPage(target: 'login' | 'register') {
  page.value = target
  // 切换页面时清空密码；用户名保留，方便注册完直接登录
  password.value = ''
  confirmPassword.value = ''
  registerError.value = ''
}

// 原型阶段没有后端：点击登录就直接进入主窗口
function handleLogin() {
  emit('logged-in', username.value.trim() || '未命名用户')
}

// 原型阶段没有后端：两次密码一致就算注册成功，回到登录页
function handleRegister() {
  if (password.value !== confirmPassword.value) {
    registerError.value = '两次输入的密码不一致'
    return
  }
  switchPage('login')
}
</script>

<style lang="scss" scoped>
.login-window {
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
}

.panel {
  display: flex;
  flex-direction: column;
  gap: 12px;
  width: 280px;
}

.panel h1 {
  margin: 0 0 8px;
  font-size: 20px;
  text-align: center;
}

.panel input {
  height: 36px;
  padding: 0 10px;
  border: 1px solid #c9cdd4;
  border-radius: 4px;
  font-size: 14px;
  box-sizing: border-box;
}

.panel button {
  height: 36px;
  border: none;
  border-radius: 4px;
  font-size: 14px;
  cursor: pointer;
}

.panel button:not(.link) {
  background: #165dff;
  color: #fff;
}

.link {
  background: none;
  color: #165dff;
}

.error {
  margin: 0;
  font-size: 12px;
  color: #f53f3f;
}
</style>
