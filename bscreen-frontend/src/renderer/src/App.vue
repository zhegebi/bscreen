<template>
  <RoomWindow v-if="isRoom" />
  <LobbyWindow v-else-if="isLobby" />
  <LoginWindow v-else @logged-in="handleLoggedIn" />
</template>

<script lang="ts" setup>
import LoginWindow from './components/LoginWindow.vue'
import LobbyWindow from './components/LobbyWindow.vue'
import RoomWindow from './components/RoomWindow.vue'

// 登录窗口、主窗口和房间窗口是三个 Electron 窗口，加载的是同一个页面，
// 由主进程在地址后面加上 hash 来区分：主窗口是 #/lobby，房间窗口是 #/room，其余情况都按登录窗口处理。
const hash = window.location.hash
const isLobby = hash === '#/lobby'
const isRoom = hash === '#/room'

// 原型阶段没有后端：登录成功后只需要告诉主进程打开主窗口
function handleLoggedIn(username: string) {
  window.bscreen.loginSuccess(username)
}
</script>

<style lang="scss" scoped></style>
