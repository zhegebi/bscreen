import { app, shell, BrowserWindow, ipcMain } from 'electron'
import { join } from 'path'
import { electronApp, optimizer, is } from '@electron-toolkit/utils'

let loginWindow: BrowserWindow | null = null
let lobbyWindow: BrowserWindow | null = null
let roomWindow: BrowserWindow | null = null

// 原型阶段没有后端：登录时填写的用户名由主进程保管，打开窗口时交给窗口显示
let currentUsername = ''

// 原型阶段没有后端：通过“创建房间”进入时自己是房主，通过“加入房间”进入时是普通成员
let isRoomOwner = false

// 应用正在退出时，不再打开新的窗口
let isQuitting = false

// 各个窗口加载的是同一个页面，靠地址里的 hash 区分要显示的内容
function loadPage(win: BrowserWindow, hash: string) {
  if (is.dev && process.env['ELECTRON_RENDERER_URL']) {
    win.loadURL(`${process.env['ELECTRON_RENDERER_URL']}#${hash}`)
  } else {
    win.loadFile(join(__dirname, '../renderer/index.html'), { hash })
  }
}

interface AppWindowOptions {
  width: number
  height: number
  resizable?: boolean
}

// 创建应用窗口：统一设置预加载脚本，并等页面准备好再显示，避免看到白屏
function createAppWindow(options: AppWindowOptions, hash: string): BrowserWindow {
  const win = new BrowserWindow({
    width: options.width,
    height: options.height,
    resizable: options.resizable ?? true,
    show: false,
    autoHideMenuBar: true,
    webPreferences: {
      preload: join(__dirname, '../preload/index.js')
    }
  })

  win.on('ready-to-show', () => {
    win.show()
  })

  // 页面里的外部链接交给系统浏览器打开，不在应用里新开窗口
  win.webContents.setWindowOpenHandler((details) => {
    shell.openExternal(details.url)
    return { action: 'deny' }
  })

  loadPage(win, hash)
  return win
}

// 登录窗口：尺寸较小，不允许调整大小
function createLoginWindow() {
  loginWindow = createAppWindow({ width: 360, height: 480, resizable: false }, '/login')
  loginWindow.on('closed', () => {
    loginWindow = null
  })
}

// 主窗口：创建或加入房间的窗口
function createLobbyWindow() {
  lobbyWindow = createAppWindow({ width: 960, height: 640 }, '/lobby')
  lobbyWindow.on('closed', () => {
    lobbyWindow = null
  })
}

// 房间窗口：进入房间之后的窗口
function createRoomWindow() {
  roomWindow = createAppWindow({ width: 1120, height: 720 }, '/room')
  roomWindow.on('closed', () => {
    roomWindow = null
    // 房间窗口关闭后回到主窗口
    if (!isQuitting) createLobbyWindow()
  })
}

// 登录窗口发来：登录成功。
// 先打开主窗口，再关闭登录窗口，这样切换的过程中始终有窗口存在，应用不会退出。
ipcMain.on('login-success', (_event, username: string) => {
  currentUsername = typeof username === 'string' ? username : ''
  if (!lobbyWindow) createLobbyWindow()
  loginWindow?.close()
})

// 主窗口发来：退出登录。同样先打开登录窗口，再关闭主窗口。
ipcMain.on('logout', () => {
  if (!loginWindow) createLoginWindow()
  lobbyWindow?.close()
})

// 主窗口询问：当前登录的用户名
ipcMain.handle('get-current-user', () => currentUsername)

// 主窗口发来：创建或加入了一个房间。先打开房间窗口，再关闭主窗口。
ipcMain.on('enter-room', (_event, isOwner: unknown) => {
  isRoomOwner = isOwner === true
  if (!roomWindow) createRoomWindow()
  lobbyWindow?.close()
})

// 房间窗口发来：退出房间或关闭房间。房间窗口关闭后，主窗口会重新打开。
ipcMain.on('leave-room', () => {
  roomWindow?.close()
})

// 房间窗口询问：当前房间的信息
ipcMain.handle('get-room-info', () => ({ isOwner: isRoomOwner }))

// Quit when all windows are closed, except on macOS. There, it's common
// for the app and menu bar to stay active until the user quits
// explicitly with Cmd + Q.
app.on('window-all-closed', () => {
  if (process.platform !== 'darwin') {
    app.quit()
  }
})

app.on('before-quit', () => {
  isQuitting = true
})

app.whenReady().then(() => {
  // Set app user model id for windows
  electronApp.setAppUserModelId('com.electron')

  // 开发时按 F12 打开开发者工具，生产环境忽略 Ctrl+R
  app.on('browser-window-created', (_, window) => {
    optimizer.watchWindowShortcuts(window)
  })

  createLoginWindow()

  app.on('activate', () => {
    // On macOS it's common to re-create a window in the app when the
    // dock icon is clicked and there are no other windows open.
    if (BrowserWindow.getAllWindows().length === 0) createLoginWindow()
  })
})
