<template>
  <div class="member-panel">
    <div class="panel-header">成员（{{ members.length }}）</div>
    <ul class="member-list">
      <li v-for="member in members" :key="member.id" class="member-row">
        <span class="avatar" :style="{ backgroundColor: member.color }">{{
          member.name.charAt(0)
        }}</span>
        <span class="member-name">
          {{ member.name }}
          <span v-if="member.isSelf" class="tag">我</span>
          <span v-if="member.isOwner" class="tag">房主</span>
        </span>
        <!-- 点击图标：静音或取消静音；悬浮在图标上：显示调节音量的滑块。
             自己这一行没有音量图标，因为不需要调节自己发出去的声音。 -->
        <HoverPopover v-if="!member.isSelf" placement="left">
          <template #trigger>
            <button
              type="button"
              class="volume-button"
              :class="{ muted: member.muted }"
              @click="member.muted = !member.muted"
            >
              <svg
                v-if="member.muted"
                viewBox="0 0 24 24"
                width="20"
                height="20"
                fill="none"
                stroke="currentColor"
                stroke-width="1.8"
                stroke-linecap="round"
                stroke-linejoin="round"
              >
                <path d="M4 9v6h4l5 4V5L8 9H4z" />
                <path d="M16.5 9.5l5 5M21.5 9.5l-5 5" />
              </svg>
              <svg
                v-else
                viewBox="0 0 24 24"
                width="20"
                height="20"
                fill="none"
                stroke="currentColor"
                stroke-width="1.8"
                stroke-linecap="round"
                stroke-linejoin="round"
              >
                <path d="M4 9v6h4l5 4V5L8 9H4z" />
                <path d="M16 9a4 4 0 0 1 0 6M18.5 6.5a7.5 7.5 0 0 1 0 11" />
              </svg>
            </button>
          </template>
          <div class="slider-row">
            <span>{{ member.name }} 的音量</span>
            <input v-model.number="member.volume" type="range" min="0" max="100" />
            <span>{{ member.volume }}</span>
          </div>
        </HoverPopover>
      </li>
    </ul>
  </div>
</template>

<script lang="ts" setup>
import HoverPopover from './HoverPopover.vue'
import type { RoomMember } from '../types/room'

defineProps<{
  members: RoomMember[]
}>()
</script>

<style lang="scss" scoped>
.member-panel {
  height: 100%;
  display: flex;
  flex-direction: column;
}

.panel-header {
  flex: none;
  padding: 12px 16px;
  border-bottom: 1px solid #e5e6eb;
  font-size: 16px;
  font-weight: 600;
}

.member-list {
  flex: 1;
  margin: 0;
  padding: 8px 0;
  overflow-y: auto;
  list-style: none;
}

.member-row {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 16px;
}

.member-row:hover {
  background: #f7f8fa;
}

.avatar {
  flex: none;
  width: 32px;
  height: 32px;
  border-radius: 50%;
  color: #fff;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-size: 14px;
}

.member-name {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: center;
  gap: 4px;
  overflow: hidden;
  white-space: nowrap;
  font-size: 14px;
}

.tag {
  flex: none;
  padding: 0 4px;
  border-radius: 2px;
  background: #e5e6eb;
  color: #4e5969;
  font-size: 12px;
}

.volume-button {
  border: none;
  background: none;
  padding: 4px;
  color: #4e5969;
  display: inline-flex;
  cursor: pointer;
}

.volume-button.muted {
  color: #c9cdd4;
}

.slider-row {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 14px;
}

.slider-row input {
  width: 120px;
}
</style>
