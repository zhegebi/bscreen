<template>
  <div class="backdrop" @dblclick.self="emit('close')">
    <div class="join-window">
      <div class="title-bar">
        <span>加入房间</span>
        <button type="button" class="close" @click="emit('close')">×</button>
      </div>
      <input v-model="roomCode" type="text" placeholder="房间号" />
      <button type="button" class="join" @click="emit('join')">加入房间</button>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { ref } from 'vue'

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'join'): void
}>()

const roomCode = ref('')
</script>

<style lang="scss" scoped>
.backdrop {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.35);
  display: flex;
  align-items: center;
  justify-content: center;
}

.join-window {
  width: 320px;
  padding: 16px;
  box-sizing: border-box;
  background: #fff;
  border-radius: 8px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.title-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 16px;
  font-weight: 600;
}

.close {
  border: none;
  background: none;
  font-size: 18px;
  cursor: pointer;
}

.join-window input {
  height: 36px;
  padding: 0 10px;
  border: 1px solid #c9cdd4;
  border-radius: 4px;
  font-size: 14px;
  box-sizing: border-box;
}

.join {
  height: 36px;
  border: none;
  border-radius: 4px;
  background: #165dff;
  color: #fff;
  font-size: 14px;
  cursor: pointer;
}
</style>
