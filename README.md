# DisplayHub

<p align="center"><img src="brand/logo-128.png" width="112" alt="DisplayHub logo"></p>

一个极轻量的常驻托盘/菜单栏小工具：按快捷键或点一下图标，就把「当前这台机器」切到共享显示器的输入源上。
同一套 Go 代码，编译出 **Windows** 和 **macOS** 两个版本。

> 首版功能：显示器输入源切换（DDC/CI，VCP `0x60`）。架构按「功能 = 模块」组织，后续亮度、音量等直接加 feature 即可。

## 品牌与图标

- 图形：左右两段弧形托架围着一颗菱形——**两台机器围着一个中枢**（DisplayHub），不带显示器轮廓，不会和 macOS 屏幕共享等系统图标混淆。
- 配色：紫罗兰 `#6D28D9` → 玫红 `#DB2777` 斜向渐变底 + 纯白图形。
- 资产：
  - `brand/logo.svg`（矢量母版）、`brand/logo-512.png`、`brand/logo-128.png`
  - `internal/app/assets/icon.ico`：Windows 托盘 + exe 内嵌图标（16–256px 多尺寸）
  - `internal/app/assets/icon.icns`：macOS 应用图标（16–1024px）
  - `internal/app/assets/tray_template.png` / `tray_regular.png`：macOS 菜单栏模板图标（黑色带透明，系统自动适配明暗菜单栏）
  - `brand/` 与 `internal/app/assets/` 全部由 `go run ./tools/genicon` 生成，改设计只需改这个文件。

## 交互

| 动作 | 效果 |
| --- | --- |
| **左键单击**托盘 / 菜单栏图标 | 直接「让我上屏」：把显示器切到本机 |
| **右键单击**图标 | 打开菜单 |
| 全局快捷键（默认 Windows `Ctrl+Alt+M` / macOS `Ctrl+Alt+M`） | 同上，可在配置里改 |
| 菜单 → 切到另一台 | 从当前机器把显示器切到另一台。默认 Mac 切 HDMI-1，Windows 切 DP-1 |
| 菜单 → 试切输入源 | 只发一次切换指令，不改配置（用来确认本机接在哪个口） |
| 菜单 → 本机输入源 | 勾选本机对应的输入值（Windows 一般是 `0x11` HDMI-1 或 `0x12` HDMI-2；Mac 是 `0x0f` DP-1） |
| 菜单 → 开机自启 | 勾选后登录即启动 |
| 菜单 → 打开配置文件 / 重新加载配置 | 改完快捷键等配置后点「重新加载配置」生效 |

> Windows 10/11 默认会把新出现的托盘图标收进右下角 `^` 折叠区，可以把它拖出来固定。

## 目录结构

```text
main.go                         入口
internal/
  app/                          装配：托盘、热键、HTTP、日志、菜单渲染
  config/                       JSON 配置读写与默认值
  ddc/                          DDC/CI 适配层
    open_windows.go             Windows：系统 dxva2.dll（零依赖）
    open_darwin.go              macOS：调用 m1ddc（命令模板可配）
  features/displayswitch/       功能①：显示器输入源切换（菜单 / 路由 / 切换逻辑）
  feature/                      Feature 接口（菜单项、路由、后台任务）
  hotkeyx/                      热键字符串解析（"Ctrl+Alt+M"）
  autostart/                    开机自启（注册表 Run 项 / LaunchAgent）
  server/                       本机 HTTP API + 局域网互备端点
assets 由 tools/genicon 生成    品牌图标（ico / icns / png，矢量母版在 brand/）
rsrc_windows_amd64.syso         Windows 资源对象：exe 图标 + 版本信息 + manifest（go-winres 生成）
```

新增功能 = 在 `internal/features/` 下新建一个包，实现 `feature.Feature`（`Menu()` 返回菜单项、`Routes()` 返回 HTTP 路由），在 `internal/app/app.go` 的 `features` 列表里加一行。

## 构建

### Windows

```powershell
go build -trimpath -ldflags "-H=windowsgui -s -w" -o bin\displayhub.exe .
```

`-H=windowsgui` 必须带：它把程序标记成窗口程序，启动时不会弹出黑色控制台窗口（否则关掉黑框等于退出程序）。或者直接跑 `scripts\build_windows.ps1`。

exe 的图标、版本信息、manifest 来自根目录的 `rsrc_windows_amd64.syso`（已入库，`go build` 自动带上）。改了图标或版本号后用 go-winres 重新生成：

```powershell
go install github.com/tc-hib/go-winres@latest
go-winres simply --icon internal/app/assets/icon.ico --manifest gui --arch amd64 --out rsrc `
  --product-name "DisplayHub" --file-description "DisplayHub - switch shared monitor input from the tray" `
  --product-version 0.1.0 --file-version 0.1.0 --original-filename displayhub.exe `
  --copyright "Copyright (c) 2027 DisplayHub contributors"
```

### macOS（需在 Mac 上执行）

前置：`xcode-select --install`（cgo 需要）、Go 工具链、[m1ddc](https://github.com/waydabber/m1ddc)（放到 PATH 里，或改配置里的 `mac_ddc_cmd`）。

```bash
go build -trimpath -ldflags "-s -w" -o build/DisplayHub .
bash scripts/make_mac_app.sh        # 可选：打成 DisplayHub.app（LSUIElement，不占 Dock）
```

首次运行需要：
- 系统设置 → 隐私与安全性 → 辅助功能：允许 DisplayHub（全局热键走 CGEventTap，需要该权限）
- 若下载的 m1ddc 无法执行：`chmod +x` 并 `xattr -d com.apple.quarantine m1ddc`
- 未签名应用首次打开：右键 → 打开

## 配置文件

位置：Windows `%APPDATA%\displayhub\config.json`；macOS `~/Library/Application Support/displayhub/config.json`。首次启动自动生成。

| 字段 | 默认（Win / Mac） | 说明 |
| --- | --- | --- |
| `name` | `windows` / `mac` | 这台机器的名字（显示用） |
| `self_input` | `0x11` / `0x0f` | 本机对应的显示器输入值（十六进制） |
| `other_input` | `0x0f` / `0x11` | 另一台机器接入的显示器输入值，改配置后点「重新加载配置」 |
| `hotkey` | `Ctrl+Alt+M` | 全局热键；macOS 可用 `Cmd+Alt+M`、`Ctrl+Shift+F9` 等 |
| `listen` | `0.0.0.0:17890` | HTTP 监听地址（本机 API + 互备端点） |
| `peer_host` | 空 | 另一台机器的 IP；留空则关闭互备 |
| `peer_port` | `0` | 0 表示与 `listen` 端口相同 |
| `token` | 空 | 可选共享密钥；设置后请求需带 `X-Token` 头或 `?token=` |
| `autostart` | `false` | 开机自启开关（以菜单勾选为准） |
| `monitor_index` | `0` | 多显示器时选哪块物理屏 |
| `mac_ddc_cmd` | `m1ddc display 1 set input {value}` | 仅 macOS，`{value}` 会替换为十进制，例如 DP-1 为 `15`。自定义命令需要十六进制时可用 `{value_hex}`。 |

### 两台机器互备

两台都装好后，各自把 `peer_host` 填成对方 IP、`token` 填成同一个随机串（可选）。按「让我上屏」时，先由本机写 `0x60`。本机写入报错时才请对端写同一个目标值。显示器需要时间稳定，切换期间及请求结束后的 5 秒内会拒绝新切换，HTTP 返回 429。`0x60` 读回值不可靠，切换结果以实际画面为准。

## HTTP API

改写 `token` 后每个请求需带 `X-Token` 头（或 `?token=`）。

```http
GET  /api/status
POST /api/switch             # 让我上屏（等于按快捷键）
POST /api/peer/select        # body: {"value":"0x0f"}，局域网互备代切用
```

示例：

```powershell
curl -X POST http://127.0.0.1:17890/api/switch
curl http://127.0.0.1:17890/api/status
```

## 已知限制

- `0x60` 的「当前输入」在本显示器上读回无效，工具不做状态显示与校验。
- 输入源切走时系统可能判定显示器断开：窗口重排、切回有 2～3 秒延迟，属系统行为。
- macOS 端首版通过 `m1ddc` 走私有 IOKit 路径，未内置；如 m1ddc 不在 PATH 请改 `mac_ddc_cmd` 为绝对路径。
- 局域网互备端点默认无鉴权（绑 `0.0.0.0`），公共网络建议设 `token` 或改 `listen` 为 `127.0.0.1:17890`（关闭互备）。
- 日志：配置目录下 `displayhub.log`。
