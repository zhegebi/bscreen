// 房间窗口里用到的类型

export interface RoomMember {
  id: string
  name: string
  // 头像的背景色
  color: string
  isOwner: boolean
  // 是不是当前登录的用户自己
  isSelf: boolean
  // 自己是否把这位成员静音
  muted: boolean
  // 自己听到这位成员的音量，从 0 到 100
  volume: number
}

export interface ChatMessage {
  id: number
  name: string
  content: string
}
