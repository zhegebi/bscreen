import { contextBridge, ipcRenderer } from 'electron'

// 暴露给渲染进程的窄接口。渲染进程不能直接使用 ipcRenderer，
// 只能通过下面这几个方法，请主进程在窗口之间切换。
contextBridge.exposeInMainWorld('bscreen', {
  // 登录窗口使用：登录成功后，请主进程打开主窗口
  loginSuccess(username: string): void {
    ipcRenderer.send('login-success', username)
  },

  // 主窗口使用：退出登录后，请主进程重新打开登录窗口
  logout(): void {
    ipcRenderer.send('logout')
  },

  // 主窗口使用：向主进程询问当前登录的用户名
  getCurrentUser(): Promise<string> {
    return ipcRenderer.invoke('get-current-user')
  },

  // 主窗口使用：创建或加入房间后，请主进程打开房间窗口
  enterRoom(isOwner: boolean): void {
    ipcRenderer.send('enter-room', isOwner)
  },

  // 房间窗口使用：退出房间或关闭房间后，请主进程关闭房间窗口
  leaveRoom(): void {
    ipcRenderer.send('leave-room')
  },

  // 房间窗口使用：向主进程询问当前自己是不是房主
  getRoomInfo(): Promise<{ isOwner: boolean }> {
    return ipcRenderer.invoke('get-room-info')
  },
})
