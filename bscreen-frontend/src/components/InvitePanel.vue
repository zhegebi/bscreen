<template>
  <div class="dialog-backdrop" @dblclick.self="emit('close')">
    <div class="invite-panel">
      <button type="button" class="close" @click="emit('close')">×</button>
      <p class="invite-text">
        {{ inviteLine1 }}
        <br />
        {{ inviteLine2 }}
      </p>
      <button type="button" class="copy" @click="copyInvite">{{ copyButtonText }}</button>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { computed, onBeforeUnmount, ref } from 'vue'

// 邀请的浮窗：显示邀请信息和房间号
const props = defineProps<{
  // 发出邀请的成员，也就是当前用户
  inviterName: string
  // 房间的房主
  ownerName: string
}>()

const emit = defineEmits<{
  (e: 'close'): void
}>()

// 原型阶段还没有真实的房间号，先用 xxxx 占位
const roomCode = 'xxxx'

// 邀请的文字：显示在浮窗里，也是“复制”按钮复制的内容
const inviteLine1 = computed(() => `"${props.inviterName}"邀请您加入"${props.ownerName}"的房间`)
const inviteLine2 = computed(() => `房间号：${roomCode}`)

// “复制”按钮的状态：点击后短暂地显示“已复制”，复制失败时显示“复制失败”
type CopyState = 'idle' | 'copied' | 'failed'
const copyState = ref<CopyState>('idle')

const copyButtonText = computed(() => {
  if (copyState.value === 'copied') return '已复制'
  if (copyState.value === 'failed') return '复制失败'
  return '复制'
})

let copyTimer: number | undefined

// 把邀请的文字复制到剪贴板
async function copyInvite() {
  try {
    await navigator.clipboard.writeText(`${inviteLine1.value}\n${inviteLine2.value}`)
    copyState.value = 'copied'
  } catch {
    copyState.value = 'failed'
  }

  // 一段时间后恢复成原来的样子
  clearTimeout(copyTimer)
  copyTimer = window.setTimeout(() => {
    copyState.value = 'idle'
  }, 1500)
}

onBeforeUnmount(() => clearTimeout(copyTimer))
</script>

<style lang="scss" scoped>
.dialog-backdrop {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.35);
  display: flex;
  align-items: center;
  justify-content: center;
}

.invite-panel {
  position: relative;
  width: 360px;
  padding: 32px 24px 24px;
  box-sizing: border-box;
  background: #fff;
  border-radius: 8px;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 20px;
}

.close {
  position: absolute;
  top: 8px;
  right: 12px;
  border: none;
  background: none;
  font-size: 18px;
  cursor: pointer;
}

.invite-text {
  margin: 0;
  font-size: 16px;
  line-height: 1.8;
  text-align: center;
}

.copy {
  width: 120px;
  height: 36px;
  border: none;
  border-radius: 4px;
  background: #165dff;
  color: #fff;
  font-size: 14px;
  cursor: pointer;
}
</style>
