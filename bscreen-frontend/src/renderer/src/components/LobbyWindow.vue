<template>
  <div class="lobby-window">
    <header class="top-bar">
      <div class="user-info">
        <span class="avatar">{{ username.charAt(0) }}</span>
        <span>{{ username }}</span>
      </div>
      <!-- 占位的按钮：目前只有“退出登录”有作用，点击后回到登录窗口 -->
      <div class="top-bar-actions">
        <button type="button">设置</button>
        <button type="button" @click="handleLogout">退出登录</button>
      </div>
    </header>

    <main class="actions">
      <div class="action">
        <button type="button" class="action-button" @click="handleCreateRoom">
          <svg
            viewBox="0 0 48 48"
            width="48"
            height="48"
            fill="none"
            stroke="currentColor"
            stroke-width="2.5"
            stroke-linecap="round"
            stroke-linejoin="round"
          >
            <rect x="6" y="8" width="36" height="24" rx="3" />
            <path d="M18 40h12M24 32v8" />
            <path d="M24 14v12M18 20h12" />
          </svg>
        </button>
        <div class="action-caption">
          <span>创建房间</span>
          <!-- 鼠标悬停在箭头上时，显示下面的浮窗 -->
          <span class="dropdown-trigger">
            <svg
              viewBox="0 0 16 16"
              width="14"
              height="14"
              fill="none"
              stroke="currentColor"
              stroke-width="1.5"
              stroke-linecap="round"
              stroke-linejoin="round"
            >
              <path d="M3.5 6l4.5 4.5L12.5 6" />
            </svg>
            <div class="popover">
              <label>
                <input v-model="usePersonalRoomCode" type="checkbox" />
                <span>使用个人房间号</span>
              </label>
            </div>
          </span>
        </div>
      </div>

      <div class="action">
        <button type="button" class="action-button" @click="joinWindowOpen = true">
          <svg
            viewBox="0 0 48 48"
            width="48"
            height="48"
            fill="none"
            stroke="currentColor"
            stroke-width="2.5"
            stroke-linecap="round"
            stroke-linejoin="round"
          >
            <rect x="6" y="8" width="36" height="24" rx="3" />
            <path d="M18 40h12M24 32v8" />
            <path d="M14 20h16M24 14l6 6-6 6" />
          </svg>
        </button>
        <div class="action-caption">
          <span>加入房间</span>
        </div>
      </div>
    </main>

    <JoinRoomWindow v-if="joinWindowOpen" @close="joinWindowOpen = false" @join="handleJoinRoom" />
  </div>
</template>

<script lang="ts" setup>
import { ref } from 'vue'
import JoinRoomWindow from './JoinRoomWindow.vue'

// 原型阶段没有后端：登录时填写的用户名由主进程保管，这里向主进程询问
const username = ref('')
window.bscreen.getCurrentUser().then((name) => {
  username.value = name
})

// 退出登录：请主进程关闭主窗口并重新打开登录窗口
function handleLogout() {
  window.bscreen.logout()
}

// 创建房间：原型阶段直接进入房间窗口，并把自己当作房主
function handleCreateRoom() {
  window.bscreen.enterRoom(true)
}

// 加入房间：原型阶段直接进入房间窗口，自己是普通成员
function handleJoinRoom() {
  window.bscreen.enterRoom(false)
}

// “使用个人房间号”的勾选状态。原型阶段只记录勾选与否，不参与任何逻辑。
const usePersonalRoomCode = ref(false)

// “加入房间”的窗口是否打开
const joinWindowOpen = ref(false)
</script>

<style lang="scss" scoped>
.lobby-window {
  height: 100%;
  display: flex;
  flex-direction: column;
}

.top-bar {
  height: 48px;
  padding: 0 16px;
  box-sizing: border-box;
  display: flex;
  align-items: center;
  justify-content: space-between;
  border-bottom: 1px solid #e5e6eb;
}

.user-info {
  display: flex;
  align-items: center;
  gap: 8px;
}

.avatar {
  width: 28px;
  height: 28px;
  border-radius: 50%;
  background: #165dff;
  color: #fff;
  display: inline-flex;
  align-items: center;
  justify-content: center;
}

.top-bar-actions {
  display: flex;
  gap: 8px;
}

.top-bar-actions button {
  border: none;
  background: none;
  color: #4e5969;
  cursor: pointer;
}

.actions {
  flex: 1;
  box-sizing: border-box;
  display: flex;
  justify-content: center;
  gap: 72px;
  padding-top: 80px;
}

.action {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
}

.action-button {
  width: 96px;
  height: 96px;
  border: none;
  border-radius: 12px;
  background: #e8f3ff;
  color: #165dff;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
}

.action-caption {
  display: flex;
  align-items: center;
  font-size: 14px;
}

.dropdown-trigger {
  position: relative;
  display: inline-flex;
  padding: 4px;
  color: #4e5969;
  cursor: pointer;
}

.popover {
  display: none;
  position: absolute;
  top: 100%;
  left: 0;
  padding: 10px 12px;
  background: #fff;
  border: 1px solid #c9cdd4;
  border-radius: 6px;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.12);
  white-space: nowrap;
}

.dropdown-trigger:hover .popover {
  display: block;
}

.popover label {
  display: flex;
  align-items: center;
  gap: 6px;
  cursor: pointer;
}
</style>
