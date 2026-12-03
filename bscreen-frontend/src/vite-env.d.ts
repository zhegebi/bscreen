/// <reference types="vite/client" />

// electron/preload.ts 通过 contextBridge 暴露给渲染进程的接口
interface Window {
  bscreen: {
    /** 登录窗口使用：登录成功后，请主进程打开主窗口 */
    loginSuccess(username: string): void
    /** 主窗口使用：退出登录后，请主进程重新打开登录窗口 */
    logout(): void
    /** 主窗口使用：向主进程询问当前登录的用户名 */
    getCurrentUser(): Promise<string>
  }
}
