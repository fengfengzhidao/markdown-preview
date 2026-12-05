# 墨页

简约的本地 Markdown 阅读器，使用 Go、Wails v3、Vue 3 和 TypeScript，交付 Windows x64 与 macOS（Intel / Apple Silicon）桌面版。

## 下载

从 [Releases](https://github.com/fengfengzhidao/markdown-preview/releases/latest) 下载对应平台的压缩包：

- Windows x64：`MarkdownLite-windows-amd64.zip`，解压后运行 `MarkdownLite.exe`，系统需要 WebView2 Runtime。
- macOS：`MarkdownLite-darwin-arm64.zip`（Apple Silicon）或 `MarkdownLite-darwin-amd64.zip`（Intel），解压后将 `MarkdownLite.app` 拖入“应用程序”。首次打开若被 Gatekeeper 拦截，右键选择“打开”即可（发布包未做商业签名）。

发布附件中的 `SHA256SUMS.txt` 提供文件校验值。

## 使用

运行 `bin/MarkdownLite.exe`。通过文件列表顶部“打开”选择一个或多个 `.md` / `.markdown` 文件，也可将文件拖入窗口，或把文件路径作为启动参数传入。

墨页使用单实例运行。再次通过 EXE 打开文件时，会在已有窗口中打开对应标签并唤起窗口。重复打开同一个文件会切换到已有标签，编辑中的内容继续保留。启动过程中或保存、重命名提示显示期间收到的文件，会排队等待界面准备完成。

窗口标题栏搭配书页图标，紧凑顶栏放置文件标签和原文 / 分栏 / 预览切换。拖动文件标签可以调整顺序，拖到标签栏边缘会自动滚动，按 Esc 可取消拖动。点击鼠标中键可以关闭标签，有未保存修改时会提示处理。右侧“…”菜单提供复制 Markdown、编辑锁定、黑夜模式切换和当前文章字数，主题选择会在下次启动时恢复。

未打开文件时显示欢迎页，提供功能说明、使用指引、快捷键，以及打开文件和新建文档的入口。

分栏宽度支持拖动调整。文件单独保留阅读位置和编辑撤销历史；“原文 / 分栏 / 预览”显示模式对所有文章统一生效，切换后新打开的文章也沿用该模式。标签上的“×”仅在当前文章显示，其他文章可用鼠标中键或 Ctrl+W 关闭。

左侧文件列表顶部提供“新建”和“打开”操作，列表记录本地文件并保持稳定顺序：点击或重新打开已有文件不会改变排列，只有新打开的文件会插入到列表前部。列表在重启后恢复，新文档首次保存、文件重命名时也会更新记录。可通过顶栏按钮折叠列表，通过条目右侧的“×”移除记录。右键条目可置顶 / 取消置顶、打开当前文件夹、复制文件路径或重命名；置顶的文件排在列表最前，重启后保留。文件路径记录保存在 `%APPDATA%\Moye\recent-files.json`。

标签总宽度超出顶栏可用空间时，显示“更多文章”按钮。点击可从菜单中切换到任意已打开的文章，菜单同时显示文件名、路径、当前文章和未保存状态，支持上下方向键选择及 Enter 切换。

右键文件标签或“更多文章”中的条目，可打开当前文件夹、复制文件路径或重命名。重命名会同步修改磁盘文件与标签信息。未保存文档可以先改名，首次保存时使用所选名称。

右键顶部标签栏的空白区域，可选择“清空所有”“新建文档”“打开文档”。“清空所有”会关闭全部标签，未保存的修改会逐篇提示保存，选择取消后可继续编辑。

编辑锁定默认开启。关闭锁定即可修改原文，预览会随输入更新。修改后的标签显示小圆点，“保存”按钮按需出现。切回锁定后可继续保存已有改动，关闭标签或退出时会提示处理尚未保存的修改。

点击文件列表顶部“新建”或按 Ctrl+N 创建未命名文档，编辑锁定默认关闭，可直接输入。锁定状态按标签页单独保留。首次按 Ctrl+S 选择保存位置，取消后保留当前文稿，后续保存继续使用所选路径。

“复制 Markdown”复制当前文件的完整原文，包含尚未保存的修改，保留原文中的标记、空格和换行。预览支持表格、任务列表、代码高亮和相对路径图片。文件使用 UTF-8 编码。

| 快捷键 | 操作 |
|---|---|
| Ctrl+N | 新建 Markdown 文档，默认允许编辑 |
| Ctrl+O | 打开文件，可多选 |
| Ctrl+W | 关闭当前标签 |
| 鼠标中键 | 关闭指向的标签 |
| Ctrl+Tab / Ctrl+Shift+Tab | 下一个 / 上一个标签 |
| Ctrl+Shift+L | 切换当前文件的编辑锁定 |
| Ctrl+Shift+C | 复制完整 Markdown |
| Ctrl+S | 保存当前文件 |

保存使用同目录临时文件写入、同步和替换。保存前检查磁盘版本，遇到外部改动时提供重新载入、覆盖保存和取消。

## 设置

侧栏底部齿轮图标打开设置，左侧菜单分为软件更新、网络代理、外观、通用：

- 软件更新：显示当前版本，从 GitHub Releases 检查新版本并展示更新日志，可一键下载并自动安装重启。
- 网络代理：配置 HTTP / HTTPS / SOCKS5 代理加速 GitHub 检查与下载，提供常用本地代理预设与连接测试，设置持久化。
- 外观：切换黑夜模式。
- 通用：管理开始菜单快捷方式（创建 / 更新 / 移除）。默认启动时自动保持快捷方式存在，便于 Windows 搜索找到“墨页”；移除后不再自动重建。

## 阅读工具

文档顶部的“大纲”可展开右侧章节导航，支持折叠子章节、点击跳转和当前章节高亮。重复标题会生成独立锚点。大纲默认收起，开关对所有文章统一生效。

分栏模式默认开启原文与预览的双向同步滚动，按 Markdown 正文块对应位置定位。点击“同步滚动”可关闭，单独阅读两侧内容。

点击“搜索预览”或按 Ctrl+Shift+F 打开预览搜索。支持中文、跨行内加粗的连续文本、区分大小写、匹配数量和循环跳转。Enter / F3 跳到下一个，Shift+Enter / Shift+F3 跳到上一个，Esc 关闭。焦点在预览区时 Ctrl+F 也可打开，原文编辑区保留 CodeMirror 自带搜索。

点击预览中的图片可放大查看，支持滚轮缩放、拖动平移、适应窗口和原始大小。图片获得焦点后可按 Enter / 空格打开，查看时按 + / - 缩放、0 适应、1 恢复原图、Esc 关闭。

允许编辑时，在原文中粘贴截图或 PNG、JPEG、GIF 图片，会保存到文档旁的 `<文档名>.assets` 目录，并在光标位置插入相对路径链接。未保存文档会先提示选择保存位置，取消后保留文稿。插入图片后按 Ctrl+S 保存 Markdown。

每个围栏或缩进代码块右上角提供“复制”按钮，复制代码正文并保留缩进与换行。

## 开发与构建

需要 Go 1.25+、Node.js 22.12+ 和 Wails CLI `v3.0.0-beta.19`。Go 模块指定 `go1.25.13` 工具链，Go 可按需自动下载。Windows 需要 WebView2 Runtime；macOS 需要 Xcode Command Line Tools。

```powershell
git clone https://github.com/fengfengzhidao/markdown-preview.git
cd markdown-preview
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0-beta.19
wails3 build
```

构建任务安装前端依赖、生成 Go 绑定、编译前端，并按当前平台输出可执行文件（Windows 为 `bin/MarkdownLite.exe`，macOS 为 `bin/MarkdownLite`）。`wails3 package` 会进一步打包成可分发的压缩包：Windows 生成 `bin/MarkdownLite-windows-amd64.zip`，macOS 生成 `MarkdownLite.app` 并 ad-hoc 签名后打成 `bin/MarkdownLite-darwin-<arch>.zip`。

开发模式使用以下命令。

```powershell
wails3 task dependencies
wails3 dev -config ./build/config.yml -port 9256
```

前端构建完成后可执行文件存储与图片路径的回归检查。

```powershell
go test ./...
go vet ./...
```

## 版本与发布

版本号遵循语义化版本（当前 `v1.0.0`），递增规则：

- 优化与修复：末位 +1，如 `v1.0.1`。
- 较大更新（新增功能、向后兼容）：中间位 +1，末位归零，如 `v1.1.0`。
- 不兼容更新：首位 +1，其余归零，如 `v2.0.0`。

发布前同步更新版本常量 `frontend/src/types.ts` 的 `APP_VERSION`、`build/config.yml`、`build/windows/info.json` 与 `build/darwin/Info.plist` 中的版本号。

推送 `v*` 标签会触发 `.github/workflows/release.yml`，自动在 Windows 与 macOS（Intel / Apple Silicon）上构建打包，并创建附带各平台压缩包与 `SHA256SUMS.txt` 的 GitHub Release：

```powershell
git tag v1.0.0
git push origin v1.0.0
```
