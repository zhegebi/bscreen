<template>
  <div class="chat-panel">
    <div class="panel-header">聊天</div>
    <!-- 上面是聊天记录 -->
    <ul ref="listElement" class="message-list">
      <li v-for="message in messages" :key="message.id" class="message">
        <span class="message-name">{{ message.name }}</span>
        <span class="message-content">{{ message.content }}</span>
      </li>
    </ul>
    <!-- 下面是输入框 -->
    <form class="message-form" @submit.prevent="send">
      <input
        ref="inputElement"
        v-model="draft"
        type="text"
        placeholder="输入消息"
        autocomplete="off"
      />
      <button type="submit">发送</button>
    </form>
  </div>
</template>

<script lang="ts" setup>
import { nextTick, ref, watch } from 'vue'
import type { ChatMessage } from '../types/room'

const props = defineProps<{
  messages: ChatMessage[]
}>()

const emit = defineEmits<{
  (e: 'send', content: string): void
}>()

// 输入框里的内容
const draft = ref('')

const listElement = ref<HTMLElement | null>(null)
const inputElement = ref<HTMLElement | null>(null)

// 点击发送或按下回车时，把内容交给房间窗口加入聊天记录
function send() {
  const content = draft.value.trim()
  if (!content) return
  emit('send', content)
  draft.value = ''
  inputElement.value?.blur()
}

// 有新消息时滚动到最下面
watch(
  () => props.messages.length,
  async () => {
    await nextTick()
    const list = listElement.value
    if (list) list.scrollTop = list.scrollHeight
  }
)
</script>

<style lang="scss" scoped>
.chat-panel {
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

.message-list {
  flex: 1;
  margin: 0;
  padding: 8px 16px;
  overflow-y: auto;
  list-style: none;
}

.message {
  margin-bottom: 12px;
  font-size: 14px;
}

.message-name {
  margin-right: 8px;
  color: #86909c;
}

.message-content {
  white-space: pre-wrap;
  word-break: break-word;
}

.message-form {
  flex: none;
  display: flex;
  gap: 8px;
  padding: 12px 16px;
  border-top: 1px solid #e5e6eb;
}

.message-form input {
  flex: 1;
  min-width: 0;
  height: 36px;
  padding: 0 10px;
  border: 1px solid #c9cdd4;
  border-radius: 4px;
  font-size: 14px;
  box-sizing: border-box;
}

.message-form button {
  padding: 0 12px;
  border: none;
  border-radius: 4px;
  background: #165dff;
  color: #fff;
  font-size: 14px;
  cursor: pointer;
}
</style>
