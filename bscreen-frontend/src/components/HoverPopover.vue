<template>
  <span class="hover-popover" :class="`placement-${placement}`">
    <slot name="trigger"></slot>
    <div class="popover">
      <slot></slot>
    </div>
  </span>
</template>

<script lang="ts" setup>
// 鼠标悬浮在触发元素上时显示弹窗。
// 触发元素放在 trigger 插槽里，弹窗的内容放在默认插槽里。
// placement 表示弹窗出现在触发元素的哪一侧。
withDefaults(
  defineProps<{
    placement?: 'top' | 'bottom' | 'left'
  }>(),
  { placement: 'bottom' },
)
</script>

<style lang="scss" scoped>
.hover-popover {
  position: relative;
  display: inline-flex;
}

.popover {
  display: none;
  position: absolute;
  z-index: 10;
  padding: 10px 12px;
  background: #fff;
  border: 1px solid #c9cdd4;
  border-radius: 6px;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.12);
  white-space: nowrap;
}

.placement-bottom .popover {
  top: 100%;
  left: 50%;
  transform: translateX(-50%);
}

.placement-top .popover {
  bottom: 100%;
  left: 50%;
  transform: translateX(-50%);
}

.placement-left .popover {
  top: 50%;
  right: 100%;
  transform: translateY(-50%);
}

.hover-popover:hover .popover {
  display: block;
}
</style>
