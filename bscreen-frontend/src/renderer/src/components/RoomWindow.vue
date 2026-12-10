<template>
  <div class="room-window" @pointermove="handlePointerMove" @pointerleave="handlePointerLeave">
    <div class="room-body">
      <!-- 主界面：有人共享时显示共享画面的占位区域，无人共享时显示成员的头像和名字 -->
      <main class="main-area">
        <div v-if="sharer" class="share-view">
          <svg
            class="share-icon"
            viewBox="0 0 48 48"
            width="64"
            height="64"
            fill="none"
            stroke="currentColor"
            stroke-width="2.5"
            stroke-linecap="round"
            stroke-linejoin="round"
          >
            <rect x="6" y="8" width="36" height="24" rx="3" />
            <path d="M18 40h12M24 32v8" />
          </svg>
          <p class="share-title">{{ sharer.isSelf ? '你' : sharer.name }} 正在共享屏幕</p>
          <p class="share-hint">这里是共享画面的占位区域</p>
        </div>
        <div v-else class="avatar-grid">
          <div v-for="member in members" :key="member.id" class="member-tile">
            <span class="avatar" :style="{ backgroundColor: member.color }">{{
              member.name.charAt(0)
            }}</span>
            <span class="member-name">
              {{ member.name }}
              <span v-if="member.isSelf" class="tag">我</span>
              <span v-if="member.isOwner" class="tag">房主</span>
            </span>
          </div>
        </div>
      </main>

      <!-- 右侧滑出的界面：同一时间只会显示成员列表或聊天中的一种 -->
      <aside class="side-panel" :class="{ open: activePanel !== null }">
        <div class="side-panel-inner">
          <MemberPanel v-if="activePanel === 'members'" :members="members" />
          <ChatPanel v-else-if="activePanel === 'chat'" :messages="messages" @send="sendMessage" />
        </div>
      </aside>
    </div>

    <!-- 底栏工具：目前都是占位 -->
    <footer
      ref="toolbarElement"
      class="toolbar"
      :class="{ hidden: !toolbarVisible, 'popovers-visible': toolbarOverflowVisible }"
      @transitionend="handleToolbarTransitionEnd"
    >
      <!-- 屏幕共享：自己共享时，这个按钮变成“关闭共享”；其他成员共享时是灰色的，点击后给出提示 -->
      <div class="tool">
        <button
          type="button"
          class="tool-button share"
          :class="{ active: isSelfSharing, unavailable: otherIsSharing }"
          @click="toggleShare"
        >
          <svg
            viewBox="0 0 24 24"
            width="24"
            height="24"
            fill="none"
            stroke="currentColor"
            stroke-width="1.8"
            stroke-linecap="round"
            stroke-linejoin="round"
          >
            <rect x="3" y="4" width="18" height="12" rx="2" />
            <path d="M9 20h6M12 16v4" />
          </svg>
          <span>{{ isSelfSharing ? '关闭共享' : '屏幕共享' }}</span>
        </button>
        <!-- 有人共享之后才出现向下箭头。悬浮上去可以调节共享声音的音量 -->
        <HoverPopover v-if="sharer" placement="top" class="arrow">
          <template #trigger>
            <svg
              viewBox="0 0 24 24"
              width="14"
              height="14"
              fill="none"
              stroke="currentColor"
              stroke-width="2"
              stroke-linecap="round"
              stroke-linejoin="round"
            >
              <path d="M6 9l6 6 6-6" />
            </svg>
          </template>
          <div class="slider-row">
            <span>{{ isSelfSharing ? '自己发出的共享音量' : '自己接收的共享音量' }}</span>
            <input v-model.number="activeShareVolume" type="range" min="0" max="100" />
            <span>{{ activeShareVolume }}</span>
            <button
              type="button"
              class="share-mute-button"
              :class="{ muted: activeShareMuted }"
              :aria-label="activeShareMuted ? '取消静音共享声音' : '静音共享声音'"
              @click.stop="toggleShareAudioMute"
            >
              {{ activeShareMuted ? '取消静音' : '静音' }}
            </button>
          </div>
        </HoverPopover>
      </div>

      <!-- 关闭共享：只有房主能看到，并且只在其他成员共享时出现 -->
      <div v-if="canForceStop" class="tool">
        <button type="button" class="tool-button stop-share" @click="stopShareDialogOpen = true">
          <svg
            viewBox="0 0 24 24"
            width="24"
            height="24"
            fill="none"
            stroke="currentColor"
            stroke-width="1.8"
            stroke-linecap="round"
            stroke-linejoin="round"
          >
            <rect x="3" y="4" width="18" height="12" rx="2" />
            <path d="M9 20h6M12 16v4" />
            <path d="M9.5 7.5l5 5M14.5 7.5l-5 5" />
          </svg>
          <span>关闭共享</span>
        </button>
      </div>

      <!-- 开启和关闭麦克风 -->
      <div class="tool">
        <button
          type="button"
          class="tool-button mic"
          :class="{ muted: !micOn }"
          @click="micOn = !micOn"
        >
          <svg
            viewBox="0 0 24 24"
            width="24"
            height="24"
            fill="none"
            stroke="currentColor"
            stroke-width="1.8"
            stroke-linecap="round"
            stroke-linejoin="round"
          >
            <rect x="9" y="3" width="6" height="11" rx="3" />
            <path d="M6 11a6 6 0 0 0 12 0M12 17v4" />
            <path v-if="!micOn" d="M4 4l16 16" />
          </svg>
          <span>{{ micOn ? '静音' : '取消静音' }}</span>
        </button>
        <!-- 悬浮在向下箭头上，可以调节自己麦克风的音量 -->
        <HoverPopover placement="top" class="arrow">
          <template #trigger>
            <svg
              viewBox="0 0 24 24"
              width="14"
              height="14"
              fill="none"
              stroke="currentColor"
              stroke-width="2"
              stroke-linecap="round"
              stroke-linejoin="round"
            >
              <path d="M6 9l6 6 6-6" />
            </svg>
          </template>
          <div class="slider-row">
            <span>麦克风音量</span>
            <input v-model.number="micVolume" type="range" min="0" max="100" />
            <span>{{ micVolume }}</span>
          </div>
        </HoverPopover>
      </div>

      <!-- 成员列表 -->
      <button
        type="button"
        class="tool-button members"
        :class="{ active: activePanel === 'members' }"
        @click="togglePanel('members')"
      >
        <svg
          viewBox="0 0 24 24"
          width="24"
          height="24"
          fill="none"
          stroke="currentColor"
          stroke-width="1.8"
          stroke-linecap="round"
          stroke-linejoin="round"
        >
          <circle cx="9" cy="8" r="3.5" />
          <path d="M3 20c0-3.5 2.5-6 6-6s6 2.5 6 6" />
          <path d="M16 4.6a3.5 3.5 0 0 1 0 6.8M17.5 14.3c2 .8 3.5 2.9 3.5 5.7" />
        </svg>
        <span>成员</span>
      </button>

      <!-- 文字聊天 -->
      <button
        type="button"
        class="tool-button chat"
        :class="{ active: activePanel === 'chat' }"
        @click="togglePanel('chat')"
      >
        <svg
          viewBox="0 0 24 24"
          width="24"
          height="24"
          fill="none"
          stroke="currentColor"
          stroke-width="1.8"
          stroke-linecap="round"
          stroke-linejoin="round"
        >
          <path
            d="M5 4h14a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2H10l-5 4v-4a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2z"
          />
        </svg>
        <span>聊天</span>
      </button>

      <!-- 邀请：点击后在窗口中显示邀请的浮窗 -->
      <button
        type="button"
        class="tool-button invite"
        :class="{ active: invitePanelOpen }"
        @click="invitePanelOpen = !invitePanelOpen"
      >
        <svg
          viewBox="0 0 24 24"
          width="24"
          height="24"
          fill="none"
          stroke="currentColor"
          stroke-width="1.8"
          stroke-linecap="round"
          stroke-linejoin="round"
        >
          <circle cx="9" cy="8" r="3.5" />
          <path d="M3 20c0-3.5 2.5-6 6-6s6 2.5 6 6" />
          <path d="M18 7v6M15 10h6" />
        </svg>
        <span>邀请</span>
      </button>

      <!-- 退出房间 -->
      <div class="tool">
        <button type="button" class="tool-button exit" @click.stop="handleExitClick">
          <svg
            viewBox="0 0 24 24"
            width="24"
            height="24"
            fill="none"
            stroke="currentColor"
            stroke-width="1.8"
            stroke-linecap="round"
            stroke-linejoin="round"
          >
            <path d="M14 4h5a1 1 0 0 1 1 1v14a1 1 0 0 1-1 1h-5" />
            <path d="M10 8l4 4-4 4M14 12H3" />
          </svg>
          <span>退出房间</span>
        </button>
        <!-- 房主点击“退出房间”后，先选择是退出房间还是关闭房间 -->
        <div v-if="exitMenuOpen" class="exit-menu">
          <button type="button" @click="leaveRoom">退出房间</button>
          <button type="button" @click="leaveRoom">关闭房间</button>
        </div>
      </div>
    </footer>

    <!-- 房主点击“关闭共享”后，先弹出确认 -->
    <ConfirmDialog
      v-if="stopShareDialogOpen"
      :message="`确定要关闭“${sharer?.name ?? ''}”的共享吗？`"
      @cancel="stopShareDialogOpen = false"
      @confirm="confirmStopShare"
    />

    <!-- 邀请的浮窗 -->
    <InvitePanel
      v-if="invitePanelOpen"
      :inviter-name="members[0].name"
      :owner-name="owner?.name ?? ''"
      @close="invitePanelOpen = false"
    />

    <!-- 提示显示在窗口中央，可自动消失，也可手动关闭 -->
    <div v-if="toast" class="toast" role="status" aria-live="polite">
      <span>{{ toast }}</span>
      <button type="button" class="toast-close" aria-label="关闭提示" @click="hideToast">×</button>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import ChatPanel from './ChatPanel.vue'
import ConfirmDialog from './ConfirmDialog.vue'
import HoverPopover from './HoverPopover.vue'
import InvitePanel from './InvitePanel.vue'
import MemberPanel from './MemberPanel.vue'
import type { ChatMessage, RoomMember } from '../types/room'

// 原型阶段没有后端，房间里的其他成员都是假数据。
// 通过“创建房间”进入时自己是房主，通过“加入房间”进入时李四是房主。
const members = reactive<RoomMember[]>([
  {
    id: 'self',
    name: '',
    color: '#165dff',
    isOwner: false,
    isSelf: true,
    muted: false,
    volume: 80
  },
  {
    id: 'member-2',
    name: '李四',
    color: '#00b42a',
    isOwner: false,
    isSelf: false,
    muted: false,
    volume: 80
  },
  {
    id: 'member-3',
    name: '王五',
    color: '#ff7d00',
    isOwner: false,
    isSelf: false,
    muted: false,
    volume: 80
  },
  {
    id: 'member-4',
    name: '赵六',
    color: '#722ed1',
    isOwner: false,
    isSelf: false,
    muted: false,
    volume: 80
  }
])

// 当前用户是不是房主，由进入房间的方式决定
const isOwner = ref(false)

// 房间的房主
const owner = computed(() => members.find((member) => member.isOwner) ?? null)

// 正在共享屏幕的成员，null 表示没有人共享
const sharerId = ref<string | null>(null)
const sharer = computed(() => members.find((member) => member.id === sharerId.value) ?? null)
const isSelfSharing = computed(() => sharerId.value === 'self')

// 是否有其他成员正在共享屏幕
const otherIsSharing = computed(() => sharer.value !== null && !sharer.value.isSelf)

// 房主可以关闭其他成员的共享，所以只在“自己是房主”并且“其他成员在共享”时显示“关闭共享”按钮
const canForceStop = computed(() => isOwner.value && otherIsSharing.value)

// 点击“屏幕共享”按钮：没人共享时开始共享，之后按钮变成“关闭共享”；
// 再点一次就关闭自己的共享，按钮恢复原样。
function toggleShare() {
  // 其他成员在共享时不能开始共享，只给出提示
  if (otherIsSharing.value) {
    showToast('当前已有人在共享')
    return
  }

  if (sharerId.value === null) {
    shareSendVolume.value = DEFAULT_SHARE_VOLUME
    shareReceiveVolume.value = DEFAULT_SHARE_VOLUME
    shareSendMuted.value = false
    shareReceiveMuted.value = false
    sharerId.value = 'self'
    return
  }

  sharerId.value = null
  // 原型阶段没有其他用户，所以房主停止自己的共享后，让李四接着开始共享（模拟），
  // 这样才能看到“关闭共享”按钮和确认弹窗。
  if (isOwner.value) sharerId.value = 'member-2'
}

// 房主点击“关闭共享”后，先弹出确认弹窗
const stopShareDialogOpen = ref(false)

// 在确认弹窗里点击“确定”：关闭其他成员的共享
function confirmStopShare() {
  stopShareDialogOpen.value = false
  sharerId.value = null
}

// 窗口中央的提示文字，显示两秒后自动消失
const toast = ref('')
let toastTimer: number | undefined

function showToast(message: string) {
  toast.value = message
  clearTimeout(toastTimer)
  toastTimer = window.setTimeout(() => {
    toast.value = ''
  }, 2000)
}

function hideToast() {
  toast.value = ''
  clearTimeout(toastTimer)
}

// 发送端和接收端的共享声音音量、静音状态彼此独立
const DEFAULT_SHARE_VOLUME = 80
const shareSendVolume = ref(DEFAULT_SHARE_VOLUME)
const shareReceiveVolume = ref(DEFAULT_SHARE_VOLUME)
const shareSendMuted = ref(false)
const shareReceiveMuted = ref(false)
const activeShareVolume = computed({
  get: () => (isSelfSharing.value ? shareSendVolume.value : shareReceiveVolume.value),
  set: (value: number) => {
    if (isSelfSharing.value) shareSendVolume.value = value
    else shareReceiveVolume.value = value
  }
})
const activeShareMuted = computed(() =>
  isSelfSharing.value ? shareSendMuted.value : shareReceiveMuted.value
)

function toggleShareAudioMute() {
  if (isSelfSharing.value) shareSendMuted.value = !shareSendMuted.value
  else shareReceiveMuted.value = !shareReceiveMuted.value
}

// 自己的麦克风是否开启，以及麦克风的音量
const micOn = ref(true)
const micVolume = ref(80)

// 鼠标活动时显示工具栏；离开工具栏后静止三秒则自动隐藏
const toolbarVisible = ref(true)
const toolbarOverflowVisible = ref(true)
const toolbarElement = ref<HTMLElement | null>(null)
let toolbarTimer: number | undefined
let pointerInToolbar = false

function clearToolbarTimer() {
  clearTimeout(toolbarTimer)
}

function scheduleToolbarHide() {
  clearToolbarTimer()
  toolbarTimer = window.setTimeout(() => {
    if (!pointerInToolbar) {
      toolbarVisible.value = false
      toolbarOverflowVisible.value = false
    }
  }, 3000)
}

function showToolbar() {
  if (!toolbarVisible.value) {
    toolbarVisible.value = true
    toolbarOverflowVisible.value = false
  }
}

function handlePointerMove(event: PointerEvent) {
  pointerInToolbar = event.target instanceof Element && event.target.closest('.toolbar') !== null
  showToolbar()
  if (pointerInToolbar) clearToolbarTimer()
  else scheduleToolbarHide()
}

function handlePointerLeave() {
  pointerInToolbar = false
  clearToolbarTimer()
  toolbarVisible.value = false
  toolbarOverflowVisible.value = false
}

function handleToolbarTransitionEnd(event: TransitionEvent) {
  if (toolbarVisible.value && event.propertyName === 'height') {
    toolbarOverflowVisible.value = true
  }
}

// 右侧滑出的界面：members 是成员列表，chat 是聊天，null 表示没有滑出。
// 同一时间只会滑出一种界面。
const activePanel = ref<'members' | 'chat' | null>(null)

// 再次点击同一个按钮时，把滑出的界面收回去
function togglePanel(panel: 'members' | 'chat') {
  activePanel.value = activePanel.value === panel ? null : panel
}

// 邀请的浮窗是否打开
const invitePanelOpen = ref(false)

// 原型阶段的聊天记录只保存在房间窗口里
const messages = reactive<ChatMessage[]>([
  { id: 1, name: '李四', content: '大家好' },
  { id: 2, name: '王五', content: '你好' }
])

function sendMessage(content: string) {
  messages.push({ id: Date.now(), name: members[0].name, content })
}

// 房主点击“退出房间”时，先选择是退出房间还是关闭房间
const exitMenuOpen = ref(false)

function handleExitClick() {
  if (isOwner.value) {
    exitMenuOpen.value = !exitMenuOpen.value
  } else {
    leaveRoom()
  }
}

// 点击其他地方时，收起退出房间的选择菜单
function closeExitMenu() {
  exitMenuOpen.value = false
}

// 退出房间和关闭房间：原型阶段都是关闭房间窗口，之后主窗口会重新打开
function leaveRoom() {
  window.bscreen.leaveRoom()
}

onMounted(async () => {
  // 原型阶段没有后端：向主进程询问自己的用户名，以及自己在房间里是不是房主
  const [name, room] = await Promise.all([
    window.bscreen.getCurrentUser(),
    window.bscreen.getRoomInfo()
  ])
  members[0].name = name
  members[0].isOwner = room.isOwner
  members[1].isOwner = !room.isOwner
  isOwner.value = room.isOwner

  window.addEventListener('click', closeExitMenu)
  pointerInToolbar = toolbarElement.value?.matches(':hover') ?? false
  if (!pointerInToolbar) scheduleToolbarHide()
})

onBeforeUnmount(() => {
  window.removeEventListener('click', closeExitMenu)
  clearTimeout(toastTimer)
  clearToolbarTimer()
})
</script>

<style lang="scss" scoped>
.room-window {
  position: relative;
  height: 100%;
  display: flex;
  flex-direction: column;
}

.room-body {
  flex: 1;
  min-height: 0;
  display: flex;
}

.main-area {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  background: #f2f3f5;
}

.share-view {
  width: 100%;
  height: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 8px;
  background: #1d2129;
  color: #fff;
}

.share-icon {
  color: #a9b4c0;
}

.share-title {
  margin: 0;
  font-size: 18px;
}

.share-hint {
  margin: 0;
  font-size: 14px;
  color: #a9b4c0;
}

.avatar-grid {
  display: flex;
  flex-wrap: wrap;
  align-content: center;
  justify-content: center;
  gap: 24px;
  padding: 24px;
}

.member-tile {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
}

.avatar {
  width: 56px;
  height: 56px;
  border-radius: 50%;
  color: #fff;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-size: 24px;
}

.member-name {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 14px;
}

.tag {
  padding: 0 4px;
  border-radius: 2px;
  background: #e5e6eb;
  color: #4e5969;
  font-size: 12px;
}

.side-panel {
  flex: none;
  width: 0;
  overflow: hidden;
  border-left: 1px solid transparent;
  box-sizing: border-box;
  transition: width 0.25s;
}

.side-panel.open {
  width: 300px;
  border-left-color: #e5e6eb;
}

.side-panel-inner {
  width: 300px;
  height: 100%;
}

.toolbar {
  position: relative;
  z-index: 5;
  flex: none;
  height: 72px;
  overflow: hidden;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 24px;
  border-top: 1px solid #e5e6eb;
  transition:
    height 0.2s,
    opacity 0.2s,
    border-top-width 0.2s,
    visibility 0s;
}

.toolbar.hidden {
  height: 0;
  opacity: 0;
  border-top-width: 0;
  pointer-events: none;
  visibility: hidden;
  transition:
    height 0.2s,
    opacity 0.2s,
    border-top-width 0.2s,
    visibility 0s linear 0.2s;
}

.toolbar.popovers-visible {
  overflow: visible;
}

.tool {
  position: relative;
  display: flex;
  align-items: center;
}

.tool-button {
  width: 72px;
  height: 56px;
  border: none;
  border-radius: 8px;
  background: none;
  color: #4e5969;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 4px;
  font-size: 12px;
  cursor: pointer;
}

.tool-button:hover {
  background: #f2f3f5;
}

/* 其他成员在共享时，“屏幕共享”按钮显示为灰色，仍然可以点击 */
.tool-button.unavailable {
  color: #c9cdd4;
}

.tool-button.unavailable:hover {
  background: none;
}

.tool-button.active {
  background: #e8f3ff;
  color: #165dff;
}

.tool-button.muted,
.tool-button.exit {
  color: #f53f3f;
}

.arrow {
  padding: 4px;
  color: #4e5969;
  cursor: pointer;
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

.share-mute-button {
  flex: none;
  padding: 4px 8px;
  border: 1px solid #c9cdd4;
  border-radius: 4px;
  background: #fff;
  color: #4e5969;
  cursor: pointer;
}

.share-mute-button.muted {
  color: #f53f3f;
}

.toast {
  position: absolute;
  top: 50%;
  left: 50%;
  z-index: 20;
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 12px 12px 12px 20px;
  transform: translate(-50%, -50%);
  background: rgba(29, 33, 41, 0.9);
  color: #fff;
  border-radius: 6px;
  font-size: 14px;
  white-space: nowrap;
}

.toast-close {
  width: 24px;
  height: 24px;
  padding: 0;
  border: none;
  border-radius: 4px;
  background: transparent;
  color: inherit;
  font-size: 20px;
  line-height: 1;
  cursor: pointer;
}

.toast-close:hover {
  background: rgba(255, 255, 255, 0.16);
}

.exit-menu {
  position: absolute;
  bottom: 100%;
  left: 50%;
  z-index: 10;
  min-width: 120px;
  margin-bottom: 4px;
  padding: 4px 0;
  transform: translateX(-50%);
  background: #fff;
  border: 1px solid #c9cdd4;
  border-radius: 6px;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.12);
}

.exit-menu button {
  display: block;
  width: 100%;
  padding: 8px 12px;
  border: none;
  background: none;
  color: #1f2329;
  text-align: left;
  font-size: 14px;
  cursor: pointer;
}

.exit-menu button:hover {
  background: #f2f3f5;
}
</style>
