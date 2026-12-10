export {}

declare global {
  interface Window {
    // preload 通过 contextBridge 暴露给渲染进程的接口
    bscreen: {
      /** 登录窗口使用：登录成功后，请主进程打开主窗口 */
      loginSuccess(username: string): void
      /** 主窗口使用：退出登录后，请主进程重新打开登录窗口 */
      logout(): void
      /** 主窗口使用：向主进程询问当前登录的用户名 */
      getCurrentUser(): Promise<string>
      /** 主窗口使用：创建或加入房间后，请主进程打开房间窗口 */
      enterRoom(isOwner: boolean): void
      /** 房间窗口使用：退出房间或关闭房间后，请主进程关闭房间窗口 */
      leaveRoom(): void
      /** 房间窗口使用：向主进程询问当前自己是不是房主 */
      getRoomInfo(): Promise<{ isOwner: boolean }>
    }
  }
}
