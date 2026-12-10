<template>
  <div class="dialog-backdrop" @dblclick.self="emit('cancel')">
    <div class="dialog">
      <p class="message">{{ message }}</p>
      <div class="actions">
        <button type="button" @click="emit('cancel')">取消</button>
        <button type="button" class="primary" @click="emit('confirm')">确定</button>
      </div>
    </div>
  </div>
</template>

<script lang="ts" setup>
// 确认弹窗：显示一段提示文字，等待用户选择取消还是确定
defineProps<{
  message: string
}>()

const emit = defineEmits<{
  (e: 'confirm'): void
  (e: 'cancel'): void
}>()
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

.dialog {
  width: 320px;
  padding: 20px;
  box-sizing: border-box;
  background: #fff;
  border-radius: 8px;
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.message {
  margin: 0;
  font-size: 14px;
}

.actions {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}

.actions button {
  height: 32px;
  padding: 0 16px;
  border: 1px solid #c9cdd4;
  border-radius: 4px;
  background: #fff;
  color: #1f2329;
  font-size: 14px;
  cursor: pointer;
}

.actions .primary {
  border: none;
  background: #165dff;
  color: #fff;
}
</style>
