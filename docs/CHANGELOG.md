# 变更记录

记录已完成的改动与其验证证据。**未验证的内容明确标注"待验证"，不得写成"通过"。**

## 2026-12-12

### 文档状态与仓库卫生整理（无功能改动）

TODO/DEVELOPMENT/CHANGELOG/README 与代码、已验证发布事实对齐；修正过期注释与死引用；整理构建依赖声明；补 IPC 单元测试。未改动协议、配置、状态语义、版本号、发布说明与 GitHub Actions。

- 文档同步：[docs/TODO.md](TODO.md) 更新发布状态（`v0.2.1` 已发布）、CUPS 系统队列追踪/远程批量幂等/死信状态、HTML 发布门槛、历史保留与覆盖率缺口；[docs/DEVELOPMENT.md](DEVELOPMENT.md) 更正 §4.4 终态语义（Windows 停在 `submitted`，CUPS 可追踪 `completed`/`unknown`）、§6 发布包范围、§7.1 CUPS 追踪提示、§8 剩余清单；[README.md](../README.md) 重建 Node.js 说明，新增 Windows 安装与发布包内容（Release 只含桌面程序，CLI/headless 需源码构建）。
- 死引用与过期注释：删除 `internal/command/doctor.go`、`cmd/print-bridge/exit.go`、`cmd/print-bridge/config_transfer.go` 中对已删除 `docs/FEATURES.md` 的引用；`internal/domain/job.go` 的 `scale_mode` 注释改为实际映射（`fill`/`fit_width`/`fit_height`/未指定 → `fit`；SumatraPDF 无 `stretch`/`center` 令牌）。
- 构建依赖：`go.mod` 增加 `tool github.com/egoist/mygo/cmd/mygo`，`go mod tidy` 后直接依赖不再误标 `// indirect`，`go.sum` 补全发布工具依赖；发布命令在 `-mod=readonly` 下仍可构建。
- 测试：新增 `internal/ipc/ipc_test.go`（帧格式往返/非法长度/坏帧、状态请求、协议版本拒绝），`internal/ipc` 覆盖率 0% → 50.0%；真实 Chromium 门控测试按生产"阻断资源即拒绝渲染"的既有设计更新预期后重跑通过。

验证（Windows 11 / Go 1.27.4 / Node 24.22）：

- `go mod tidy -diff` 无输出；`go build -mod=readonly ./...`、`GOOS=linux GOARCH=amd64`、`GOOS=darwin GOARCH=arm64` 构建通过。
- `go build -mod=readonly github.com/egoist/mygo/cmd/mygo` 通过（发布工具依赖完整）。
- `go run github.com/egoist/mygo/cmd/mygo build -skip-installer -platform windows/amd64` 成功（`PrintBridge 0.2.1`，1m29s；产物在已忽略的 `build/windows-amd64/`，未设置私钥因此不签名更新）。
- `go vet ./...`、`gofmt -l cmd internal` 通过（无输出）。
- `go test -count=1 -timeout 600s ./...` 全部通过（含新增 IPC 测试）。
- `PRINTBRIDGE_REAL_CHROMIUM=1 go test -count=1 -timeout 420s -run 'TestHTMLRealChromium|TestS01' ./internal/convert` 通过（12 项，41.7 s）；负对照确认无保护时目标可达，受保护时 0 命中并拒绝产出残缺 PDF。

未做/未验证：无真实打印机、Office/WPS、CUPS、macOS 或 0.2.0→0.2.1 客户端实机验证；未改动 `mygo.json`、`docs/RELEASES.md`、工作流与已发布资产；未推送远端。

## 2026-11-21

### 版本定为 0.2.1（0.2.0 发布闭环已验证）

`mygo.json` 的 `version` 由 `0.2.0` 提升到 `0.2.1`，把 0.2.0 之后的两项修复纳入下一版发布说明。

- 0.2.0 发布闭环已验证：推送 `v0.2.0` tag 后 GitHub Actions 的 `Release` 工作流运行成功（`status=completed`、`conclusion=success`），release 已发布（非草稿），资产含 `print-bridge-setup-0.2.0-amd64.exe`、`print-bridge-0.2.0-windows-amd64.tar.gz`、`update-windows-amd64.json`、`install.ps1`、`SHA256SUMS`（经 `api.github.com` 核对）。
- 版本与发布说明：`docs/RELEASES.md` 增加 `## 0.2.1` 小节（缺这一节时带私钥构建会直接报错）；内容为居中打印修复与参考客户端透传页面适配字段。
- 本版包含的改动：`internal/printer` 的居中映射修复（`actual`+`center` → `shrink`，1:1 上限、页面居中；`center:false` → `noscale` 左上角 1:1）、`docs/DEVELOPMENT.md` 第 7 节参考客户端透传 `scale_mode`/`direction`/`center`、以及对应的端到端测试。

验证（Windows 11 / Go 1.27.4）：

- `go test -count=1 ./internal/printer ./internal/agent ./internal/domain ./internal/command`、`go vet ./...`、`gofmt`、`go build ./...`、Linux/macOS 交叉编译均通过。
- 带私钥 `mygo build -platform windows/amd64` 成功，产出 0.2.1 的 `PrintBridge.exe`（版本资源 0.2.1）、`print-bridge-setup-0.2.1-amd64.exe`、`print-bridge-0.2.1-windows-amd64.tar.gz`、`print-bridge-0.2.0-to-0.2.1-windows-amd64.delta`（124 KB，替代 19.6 MB 整包）与 `update-windows-amd64.json`；清单 `version` 为 `0.2.1`、发布说明取自 `## 0.2.1`、带 Ed25519 签名，`SHA256SUMS` 校验通过。本次本地构建成功读取已发布的 `v0.2.0` 并生成增量，说明发布源链路可用。

待办：提交并推送 `main`，再 `git tag v0.2.1 && git push origin v0.2.1` 触发 Actions 发布；发布后用 0.2.0 客户端实机验证 `0.2.0 → 0.2.1` 自动更新（检查、增量下载、验签、重启）。

### 修复居中打印不生效（`center` 之前是无效令牌）

现象：业务方按文档传 `"center": true`（搭配 `scale_mode: "actual"`）打印 100×150 标签，内容仍落在左上角。

根因：打包的 SumatraPDF 3.6.1 的 `-print-settings` **没有 `center` 令牌**。核对 3.6.1rel 源码 `src/Print.cpp` 的 `ApplyPrintSettings`：只认 `noscale`/`shrink`/`fit`、`portrait`/`landscape`、`<n>x`、`simplex/duplex*`、`color/monochrome`、`bin=`/`paper=`/`paperkind=`/`output=`——未知令牌被**静默忽略**（没有错误分支）。更关键的是 `noscale` 的落点是物理纸张左上角（源码注释写明是刻意如此，便于表单/标签对位），所以"actual + center"从未产生居中效果。仓库此前的注释和文档误以为 SumatraPDF 支持 `center`/`stretch`。

修复（[internal/printer/printer_windows.go](internal/printer/printer_windows.go)、[printer.go](internal/printer/printer.go)）：

- 去掉无效的 `center` 令牌；改为用它选择缩放令牌：`scale_mode: "actual"` 且 `center` 为真（默认）→ `shrink`（按需缩小到打印区域内、页面居中、**绝不放大**）；`center: false` → `noscale`（1:1、物理纸张左上角）。其余 `fill`/`fit_width`/`fit_height`/未指定仍为 `fit`（SumatraPDF 本身就会居中）。
- 注释与文档改为与 SumatraPDF 实际能力一致；`scale_token_test.go` 覆盖新映射，并断言只发出 SumatraPDF 真正认识的令牌（`noscale`/`shrink`/`fit`）。

影响：`center` 之前是空操作，现在会实际改变 `actual` 任务的落点。默认 `center: true` 的任务由"左上角 1:1"变为"按需缩小、居中"——页面尺寸等于纸张时差异只来自打印区域边距；需要严格 1:1 且左上角对齐时传 `"center": false`。

验证（Windows 11 / Go 1.27.4）：`go test -count=1 ./internal/printer ./internal/agent` 通过（含新增 `TestActualSizeCentringSelectsShrink`、令牌白名单测试），`go vet`、`gofmt` 通过。**待验证**：真实 HPRT N41 上 `actual+center` 的出纸位置（本次只核对源码与单元测试，未出纸）。

局限：`center` 只能实现**页面级**居中。SumatraPDF 不会移动 PDF 页面内部的内容——PDF 页面尺寸与纸张不一致、或内容在页面里本身偏置时，需要业务方生成正确版面的 PDF（页面=标签尺寸、内容居中），或改发 `image`（图片路径按纸张 contain + 居中）。内容级居中（按纸张尺寸重建 PDF 页面并平移内容）需要引入 PDF 处理能力，尚未实现。

### 业务对接参考客户端透传页面适配字段（居中/缩放/方向）

服务端一直支持居中：`print`/`print_batch` 的任务字段 `center`（JSON 布尔，省略即居中、默认 `true`）经 `domain.Job.PaperOptions` 传给 Windows 打印后端，在 SumatraPDF 的 `-print-settings` 里追加 `center` 令牌。缺的是**文档里的参考客户端**：`docs/DEVELOPMENT.md` §7 的 `print()`/`printBatch()` 原先没有转发 `scale_mode`/`direction`/`center`，业务方照抄客户端就传不了居中。

- [docs/DEVELOPMENT.md](DEVELOPMENT.md) §7：`print()`/`printBatch()` 增加 `scale_mode`/`direction`/`center` 透传（`center` 省略即居中），并注明该参考实现由测试逐字执行。
- [internal/agent/js_documented_client_test.go](internal/agent/js_documented_client_test.go)：文档客户端的逐字副本同步修改；新增记录后端（实现 `printer.OptionedPdfPrinter`）与 4 个 PDF 任务——批量内 1 个、单独 3 个，断言到达后端的 `printer.PrintOptions` 依次为 `{fit_width,portrait,center:true}`、`{center:true 默认}`、`{actual,landscape,center:true}`、`{center:false}`，覆盖 JS 客户端 → WebSocket → Agent → 打印后端整条链路；脚本同时断言带这些字段的任务返回 `queued`。
- 文档 §4.3 已补充 `center` 的类型、默认值与生效范围（仅 PDF 渲染链路；`raw` 与 Linux/CUPS 不处理）。

验证（Windows 11 / Go 1.27.4 / Node 24.22）：

- `go test -count=1 -run TestDocumentedJSClient -v ./internal/agent` 通过，脚本输出 `{"fitting":"queued","notCentred":"queued",...}`，选项断言全部命中。
- `go test -count=1 -timeout 300s ./internal/agent` 全包通过；`go vet`、`gofmt` 通过。

服务端代码无改动：业务站点自行拼 JSON 时直接发 `"center": true`（或省略）即可，不需要升级 Agent。

### GitHub Actions 自动发布（不用本地装 gh）

新增 `.github/workflows/release.yml`：推送 `v<version>` tag 即触发发布，全程在 GitHub 上完成，本地只需 git push（不需要安装 GitHub CLI 或登录）。

- 触发与校验：`push tags: ["v*"]`；第一步校验 tag 与 `mygo.json` 的 `version` 一致，不一致直接失败，避免产物挂到错误的 release。
- 构建：`ubuntu-latest` + `actions/setup-go@v7`（`go-version-file: go.mod`），`apt-get install nsis` 后在 Linux 上交叉构建 `windows/amd64`；`CGO_ENABLED=0`。
- 签名与上传：`MYGO_UPDATER_PRIVATE_KEY` 来自仓库 Secret，`go run github.com/egoist/mygo/cmd/mygo build -upload -platform windows/amd64` 创建草稿 release 并上传归档、清单、`install.ps1`、`SHA256SUMS`、安装包（`GITHUB_TOKEN` 由工作流 `permissions: contents: write` 授权，runner 自带 `gh`）。
- 发布：上传成功后自动 `gh release edit <tag> --draft=false` 转为 latest；构建/上传失败时 release 停在草稿，客户端检查不到。最后一步回显资产清单便于核对。
- 文档：`docs/DEVELOPMENT.md` 的"发布与自动更新"改为 tag 触发流程并补充一次性 Secret 配置；`README.md` 同步说明。

验证（Windows 11 / Go 1.27.4）：

- 工作流 YAML 经 PyYAML 解析通过，结构与 MyGo 官方 `docs/github-actions.md` 的 native-UI 模板一致（去掉 Bun 前端步骤）。
- `gh`/`actions/checkout`/`actions/setup-go` 版本经 `api.github.com` 核对为当前最新（checkout v7、setup-go v7）。
- **未在 GitHub 上实际运行**：需要先在仓库添加 Secret `MYGO_UPDATER_PRIVATE_KEY`，再推送 `v0.2.0` tag 触发。首次运行结果、runner 上 `mygo build -upload` 与 NSIS 安装包生成、release 自动发布均**待验证**。

### 检查更新与签名自动更新（版本 0.2.0）

接入 MyGo 的签名自动更新，更新源为 GitHub Releases（`shiuoei/print-bridge`）。自动更新从 **0.2.0** 起步：0.1.0 没有检查逻辑，只能手动装一次 0.2.0。

- 配置：`mygo.json` 提升到 `0.2.0`，新增 `updates`（`publicKey`、`github`、`changelog: docs/RELEASES.md`）。更新签名密钥用 `mygo keygen` 生成在仓库外（`%AppData%\mygo\update-keys`），私钥只在发布构建时经 `MYGO_UPDATER_PRIVATE_KEY` 注入；`.gitignore` 增加密钥兜底忽略。
- 发布说明：新增 `docs/RELEASES.md`，每个 `## <version>` 小节就是更新窗口里的发布说明（缺失时带私钥构建会报错）。历史变更仍在 `docs/CHANGELOG.md`。
- 桌面：`cmd/desktop/main.go` 注册 `plugins/updater/native`（原生更新窗口，无 WebView；窗口语言取启动时的界面语言，切换语言后重启生效）；托盘菜单增加"检查更新…"，"关于"页新增"更新"面板（当前状态、自动检查开关、手动检查、可用版本/上次检查时间）；更新状态镜像到 `desktop` 字段，测试在不注册插件时也能渲染页面。
- 版本号：桌面与 doctor 改为读取真实版本。`appVersion()` 优先 `PRINTBRIDGE_VERSION`，否则 `mygo.App.Version()`（`mygo build` 写入 `mygo.json` 的 version），开发构建回退 `dev`；`command.Service` 新增 `Version` 字段，doctor 报告因此不再是 `dev`。
- 语言包：新增 9 个更新相关文案（中/英）。

验证（Windows 11 / Go 1.27.4）：

- 带私钥 `mygo build -platform windows/amd64` 成功：`PrintBridge.exe`（24.0 MB）、`print-bridge-setup-0.2.0-amd64.exe`（15.1 MB）、`print-bridge-0.2.0-windows-amd64.tar.gz`（19.6 MB）、`update-windows-amd64.json`、`install.ps1`、`SHA256SUMS`。清单含 `version: 0.2.0`、来自 `docs/RELEASES.md` 的说明、指向 `github.com/shiuoei/print-bridge/releases/download/v0.2.0/...` 的 URL 与 Ed25519 签名；"no version is published yet"属预期（首版无增量）。
- 安装包内打包了一份全新 `PRINTBRIDGE_DATA_DIR` 启动**打包构建**：界面为简体中文（默认语言生效）、应用图标正常、"关于"页显示版本 `0.2.0`。经 IPC 执行 `print-bridge doctor` 输出 `PrintBridge 0.2.0 (windows/amd64)`，确认 `App.Version()` 与 `Service.Version` 注入生效。
- 在"关于"页点击"检查更新…"打开**原生中文更新窗口**（标题"软件更新"，带应用图标），说明插件已注册且 `mygo.Updater.Enabled()` 为 true；检查失败并明确显示 `GET https://github.com/shiuoei/print-bridge/releases/latest/download/update-windows-amd64.json: 404 Not Found`——符合"仓库/首版尚未发布"的预期。
- `go test -count=1 -timeout 400s ./cmd/desktop ./internal/command ./internal/domain ./internal/store`、`go vet ./...`、`gofmt`、`go build ./...`、Linux/macOS 交叉编译通过。

待验证：创建 GitHub 仓库并发布 `v0.2.0` release（`mygo build -upload` + 发布草稿）后，0.2.0 客户端实机完成一次 `0.2.0 → 0.2.1` 自动更新（含增量下载与重启生效）。本次只完成到"签名产物 + 客户端检查链路"，未上传、未做真实升级。

### 默认界面语言改为简体中文

`app.language` 的默认值由 `en` 改为 `zh-CN`：全新安装，或数据目录里还没有 `config.json` 时，桌面从配置引导开始就是中文界面。

- 代码：`internal/domain/config.go` 的 `DefaultConfig()` 设置 `zh-CN`。已显式保存语言选择的配置不受影响（`store.loadConfig` 把 JSON 覆盖到默认值之上，存储值优先）；只有缺少 `app.language` 的旧配置才会继承新默认值。设置页仍可切到 English，切换后立即写回配置。
- 测试：`internal/domain/config_language_test.go` 覆盖"默认中文 / 旧配置无该键继承中文 / 已存 `en` 时保留 `en` / 非法语言被拒"；新增 `cmd/desktop/language_test.go`，用全新临时数据目录断言 `d.language`、`tr()` 与设置页渲染结果都是中文。
- 文档：`docs/DEVELOPMENT.md` 的默认语言改为 `zh-CN`，并说明已保存的选择不会被覆盖。

验证（Windows 11 / Go 1.27.4）：

- `go test -count=1 -timeout 300s ./internal/domain ./internal/store ./cmd/desktop` 通过；`go vet`、`gofmt -l cmd internal` 通过；`go build ./...` 与 Linux/macOS 交叉编译通过。
- `go run github.com/egoist/mygo/cmd/mygo build -platform windows/amd64` 重新产出 `PrintBridge.exe` 与安装器。
- 用不带 exe 资源的开发构建 + 全新 `PRINTBRIDGE_DATA_DIR` 真实启动：首次启动的配置引导为中文（"完成首次打印设置 / 1. 选择打印机 / 2. 设置纸张尺寸 / 完成设置 · 暂时跳过"），标题栏图标同时正常；核对后已销毁该测试实例并删除临时数据目录。

待验证：新安装包在真实新用户环境下的首次启动语言（本次未做全新安装）。已有安装如果配置里已存 `"language": "en"`，升级后仍是英文，需在"设置 → 界面语言"切换一次。

### 应用图标缺失：托盘有图标，应用本身没有

现象：托盘区有图标，但资源管理器里的 exe、任务栏按钮、窗口标题栏都是 Windows 默认空白图标。

根因：`mygo.json` 没有 `icon`，`resources/icon.png` 也不存在，`mygo build` 只写入 `RT_VERSION` 与 `RT_MANIFEST`，exe 内没有 `RT_ICON`/`RT_GROUP_ICON`（REA `inspect_pe_resources` 核对旧 `PrintBridge.exe`：资源目录只有类型 16 与 24，`icon_groups` 为空）。窗口类图标的来源是 `LoadIconW(instance, 1)`，资源不存在时该值为 0，标题栏与任务栏于是回落到系统默认图标。托盘之所以正常，是因为 `cmd/desktop/main.go` 里用代码画了一个 32×32 PNG 传给 `mygo.NewTray`。

修复：

- 新增 `cmd/desktop/assets/icon.png`：1024×1024 方形 PNG，圆角青绿底 + 白色打印机（配色取应用强调色 `#087F78`），用 `go:embed` 嵌入桌面程序。
- `mygo.json` 增加 `"icon": "cmd/desktop/assets/icon.png"`。`mygo build` 由它写入 exe 的七档 `RT_ICON`（16/24/32/48/64/128/256）与 ID 1 的 `RT_GROUP_ICON`，并作为 NSIS 安装器的 `MUI_ICON`/`MUI_UNICON`。
- 新增 `cmd/desktop/appicon.go`：`iconAt(size)` 按面积平均缩放内嵌图标（预乘 alpha，避免边缘发暗）。窗口用 256（Windows 再按标题栏/任务栏 DPI 缩放），托盘用 32（mygo 以 PNG 自身尺寸作为通知区图标尺寸）。窗口创建后调用 `Window.SetIcon`，因此不带 exe 资源的开发构建也有图标。
- 托盘图标改用同一素材（原实现是代码画的蓝色方块），与窗口、exe、安装器一致；`mygo.NewTray` 失败现在会写日志，避免"没有托盘图标却仍然在关闭窗口时隐藏"的静默状态。

验证（Windows 11 / Go 1.27.4）：

- `go run github.com/egoist/mygo/cmd/mygo build -platform windows/amd64` 成功：`PrintBridge.exe`（19.0 MB）、`print-bridge-setup-0.1.0-amd64.exe`（14.1 MB）。
- REA `inspect_pe_resources`：`PrintBridge.exe` 含 `RT_ICON`(3) 七项与 `RT_GROUP_ICON`(14) ID 1，16/24/32/48/64/128/256 各尺寸 `size_matches=true`；安装器同样含完整图标组。
- `shell32.ExtractIconExW` 从 exe 与安装器提取第 0 个图标并渲染，均为新图形。
- 用不带 exe 资源的开发构建真实启动（独立 `PRINTBRIDGE_DATA_DIR`）：窗口标题栏与任务栏按钮均显示新图标（截图核对）；托盘 PNG 经 `CreateIconFromResourceEx` 渲染正确，`Shell_NotifyIconGetRect` 查询托盘图标成功。
- `go test -count=1 -timeout 300s ./cmd/desktop`、`go vet ./cmd/desktop`、`gofmt -l cmd internal`、`go build ./...` 通过；`GOOS=linux GOARCH=amd64` 与 `GOOS=darwin GOARCH=arm64` 交叉编译通过。

待验证：用新安装包覆盖安装后，资源管理器、开始菜单与「应用和功能」中的图标显示。本次只核对 exe/安装器资源与未安装的开发构建，**未重新安装**。已安装的旧副本（例如 `E:\PrintBridge`）需重装或替换 exe 才会换图标。

### 仓库命名空间迁移到 GitHub

模块路径与应用标识从 `gitee.com/wxioi` 改为 `github.com/shiuoei`，本地工作目录同步迁移。

- 代码：`go.mod` 模块路径改为 `github.com/shiuoei/print-bridge`；87 个 `.go` 文件共 172 行内部 import 前缀同步替换（含尚未纳入 Git 的新文件）；`gofmt` 修正了 27 个文件的 import 分组排序。
- 文档：`AGENTS.md`、`docs/DEVELOPMENT.md` 的模块路径与 `GOCACHE` 示例路径改为 `D:\go\github.com\shiuoei\print-bridge`。
- 应用标识：`mygo.json` 的 `identifier` 由 `dev.wxioi.print-bridge` 改为 `dev.shiuoei.print-bridge`。影响面：Windows 安装器卸载注册表键（`HKCU\Software\Microsoft\Windows\CurrentVersion\Uninstall\<identifier>`）、macOS `CFBundleIdentifier`、`OpenAtLogin`/开机自启的应用 ID；**数据目录不变**（`%AppData%\print-bridge`），未迁移任何用户数据。
- 目录：仓库迁至 `D:\go\github.com\shiuoei\print-bridge`。Go 模块模式不要求目录与模块路径一致，迁移前后构建行为不变。

验证（Windows 11 / Go 1.27.4）：

- `go build ./...`、`go vet ./...` 通过。
- `go test -count=1 -timeout 400s ./...` 全部通过（12 个包 `ok`，约 50 s）。
- `go build -o print-bridge.exe ./cmd/print-bridge`、`go build -o desktop.exe ./cmd/desktop` 通过；`go version -m` 显示 `path github.com/shiuoei/print-bridge/cmd/...`。
- `go run github.com/egoist/mygo/cmd/mygo build -platform windows/amd64` 成功：`build/windows-amd64/PrintBridge.exe`（19.0 MB）与 `print-bridge-setup-0.1.0-amd64.exe`（14.1 MB）；`PrintBridge.exe` 内可见 `dev.shiuoei.print-bridge`，旧标识不存在；`SumatraPDF.exe` SHA-256 仍为 `719f689b...`。

**注意**：标识变化后，已安装的旧版本不会被新安装包原地覆盖升级，设置→应用里会留下旧条目；旧版开机自启项按旧 appID 判断，可能残留。升级前应先卸载旧版本。

待办：GitHub 上创建 `shiuoei/print-bridge` 并推送；Gitee 旧地址（匿名已 404）按需归档。安装包覆盖升级与真实打印机回归**未在本次迁移后重跑**，待验证。

### 文档整理

- 仓库文档从 8 份精简为 5 份：`README.md`、`AGENTS.md`、`docs/DEVELOPMENT.md`、`docs/CHANGELOG.md`、`docs/TODO.md`。
- 删除 `testdata/sdk-reference/`（此前 vendored 的第三方 SDK 夹具）与 `TestUpstreamNodeSDK`。仓库不再包含任何第三方 SDK 代码；协议兼容改由 `TestDocumentedJSClient` 与 `protocol_compat_test.go` 保障。
- 代码注释与文档中的历史遗留措辞已全部清除，协议约束统一改用"协议规定"表述；业务系统专有名称亦已去除，改用"兼容写法"描述。

### 纠正错误结论：HTTPS 页面不需要 wss

此前文档记载"HTTPS 页面连 `ws://127.0.0.1` 会被混合内容拦截，上线必须做 `wss://`"。**该结论是错误的**，经用户实测与规范核查纠正。

依据 [W3C Secure Contexts §3.1](https://w3c.github.io/webappsec-secure-contexts/#is-origin-trustworthy)：host 落在 `127.0.0.0/8`、`::1/128`，或为 `localhost`/`*.localhost` 时属于 potentially trustworthy origin，从 HTTPS 页面加载**不构成混合内容**。Chrome 与 Firefox 均已实现。

错误成因：把"HTTPS 不能连 `ws://`"当成无条件规则，忽略了它对 loopback 的豁免。**`wss://` 明确不需要**，不是"未实现"。

顺带明确：白名单里加的是**页面自身的 Origin**，不是 `127.0.0.1`。

### 纸张尺寸维持严格策略

`paper` 的毫米值先匹配驱动声明的纸张名，匹配不到返回 `PAPER_NOT_FOUND`。不含直传毫米值的回退。

实测（HPRT N41）：100×150、100×180、100×100 均能匹配；90×120 不在列表，返回 `PAPER_NOT_FOUND`。

理由：SumatraPDF 收到驱动不认识的 `paper=` 不报错，而是静默回退设备默认纸张，作业状态仍是 `submitted`——标签机上等于"每张都打错却看不出"。宁可明确失败。**该取舍由用户确认保持。**

## 2026-11-20

### 支持兼容协议写法

部分业务前端使用另一套写法，现在两套并存：

| 请求 | 改前 | 改后 |
| --- | --- | --- |
| `{"type":"printers"}` | `INVALID_MESSAGE` | 返回 `{type:"printers", list:[{name,isDefault}]}` |
| `pdf` + `data_base64` | 只收 `file_url` | 接受（与 `file_url` 二选一） |
| `raw` + `copies:1` | 严格拒绝 | 接受并忽略（`paper` 仍拒绝） |
| `scale_mode`/`direction`/`center` | 静默忽略 | 生效 |

改动：`internal/domain/job.go`（新增字段与校验）、`internal/convert/convert.go`（`writeInlinePayload`，大小上限按解码后字节算）、`internal/agent/agent.go`（`printers` 分支、传递缩放选项）、`internal/printer/printer_windows.go`（`PrintPDFWithOptions`）。

**两处关键修正：**

1. 最初打算把 `fit_width`→`fitwidth`。查 SumatraPDF 官方文档确认 **`-print-settings` 只支持 `noscale`/`shrink`/`fit`/`stretch`，`fitwidth`/`fitheight` 是查看器的 `-zoom` 参数**，传进去会被忽略。
2. 第一版把 `fill` 映射成 `stretch`。参照既有实现的行为后改为 `fit`——**`stretch` 按宽高独立缩放会把面单拉变形**。新增 `TestLabelScalingNeverStretches` 防止回归。

验证：新增 18 项测试；真实打印机 HPRT N41 上 `fill` 与 `actual` 两种缩放分别出纸，均到 `submitted`（7.6 s 完成两页）。

**待验证**：`fit_width`/`fit_height` 的实际视觉效果（只验证了令牌正确传递与作业 `submitted`，未逐张核对缩放比例）。

### 修复"测试页已出纸但提示 the operation timed out"

现象：点测试打印，面单确实打印，但界面显示 `the operation timed out` 并停在「正在打印…」。

用 `mygo-automation` 插件脚本化驱动真实 GUI 复现，配 goroutine dump 定位到卡死在 `test_print.go:95` 的 `slog.Info`——**打印已成功、作业已进队列，卡在成功日志上**。

根因是日志死锁。手机写 `slog.SetDefault(slog.New(logging.NewHandler(slog.Default().Handler(), logBuffer)))` 形成闭环：`slog → 自己的 handler → slog defaultHandler → log.Printf → handlerWriter → 自己的 handler`。`log` 输出锁不可重入，第二次进入即死锁，且该 goroutine 永久持锁，之后进程内任何日志调用都卡死。

修复：`logging.NewHandler` 拒绝接受 slog 自己的 `defaultHandler`；新增 `logging.Install(buffer)` 作为唯一接线入口。验证：真实桌面连续 4 次点击，每次 1 秒内恢复并显示成功消息；新增 3 项死锁回归测试（反向验证：去掉防护后立即失败）。

### Windows 安装包

`mygo build -platform windows/amd64` 产出 `PrintBridge.exe`（19.0 MB）与 setup（14.0 MB）。静默安装 7.4 s，安装后经 IPC 连续 3 次 `test.print` 均在 1.1 s 内返回 `submitted`，卸载 5.1 s、目录与注册表无残留。

**安装包未签名**，SmartScreen 会对未知发布者告警。

### 修复 HTML 渲染静默丢图

`proxy-bypass-list=<-loopback>` 使 Chromium 完全丢弃 loopback 子资源，PDF 只有 `ProcSet` 声明而无 `/XObject`，任何从本机提供的 HTML 打印都缺图且报 `submitted` 成功。

修复：移除 `<-loopback>`，改为显式 `localhost,127.0.0.1,::1` 走直连；新增 `loopbackGuard` 用 CDP `Fetch` 域拦截每个请求，loopback 请求只有命中授权 origin 才放行。反向验证：改回旧配置后同源图片测试立即失败并准确报"图片从未被请求"。

## 2026-11-17 及更早

### 功能面补齐

- **历史导出**：`history export <file> [--format csv|json] [--days N] [--status S] [--query Q]`，CSV 带 UTF-8 BOM。导出内容由 command service 生成，CLI 与桌面共用同一路径。
- **远程死信**：`remote dead-letters/{retry,delete,purge}`；重试在远程轮询关闭时明确拒绝；"全部丢弃"是独立命令，不可能通过省略参数触发。
- **桌面 UI**：白名单逐项管理（校验错误显示在字段旁，环回地址不可删除）、分组诊断、纸张下拉、主题切换、关于页、历史表格与详情时间线、配置导入导出对话框、死信面板。
- **CLI**：`task clear`、`remote dead-letters *`、`config validate [<file>]`。

### 真实缺陷修复

- **配置导出丢数据**：`config export --only service-port` 再 `import` 会清空白名单并重置远程参数。根因是 `applyFieldSelection` 从 `DefaultConfig()` 起算后整体覆盖。改为 `transfer.PartialConfig`（全字段指针 + `omitempty`）表达"键存在才覆盖"。
- **白名单可自锁**：`ip delete 127.0.0.1` 后本机 UI/CLI 被自己拒绝，且可写入 `0.0.0.0/0` 对整个 LAN 开放。新增 `Config.Normalize()`：强制注入环回、trim/去重、丢弃任意地址项；`IPAllowed` 增加环回放行旁路。
- **图片转 PDF 拉伸变形**：原实现把图片铺满整页 MediaBox。改为等比 contain + 居中，无纸张时按 203 DPI 换算。
- **`pong.agent_status` 字面量错误**：曾返回 `running`，协议规定是 `ready`。
- **Windows PDF 打印必然失败**：传入了 SumatraPDF 不存在的 `-silent` 参数，`-print-to` 本身即静默打印。
- **纸张设置被静默忽略**：`paper=100x180mm` 等尺寸表达式全部回落到驱动默认纸张。修复见 `internal/printer/paper.go`。

### 协议对齐

`printers_list` 补 `dpi/port/is_local/is_network/is_virtual`；`get_print_queue` 只返回未开始任务、状态恒 `queued`、带 `batch_id`；`raw` 显式携带 `copies` 即拒绝（2026-11-20 为兼容放宽）；非 HTML 格式携带 `wait_ms` 拒绝；`raw-html` 按 trim 后判空。

### 首次发布与验证

建立独立数据目录、配置模型、JSON 原子写入、SQLite WAL、版本迁移、异常退出任务恢复、任务状态历史及远程上报 outbox。加入 Apache-2.0 LICENSE、SumatraPDF 3.6.1 与第三方声明。

真实设备验证：HPRT N41 的 raw（TSPL）、PDF、JPEG 标签均确认实际出纸；HP Laser MFP 的 DOCX、XLSX、PPTX、内嵌 HTML、URL HTML 均已确认出纸。纸张尺寸与份数在 Windows 队列 DEVMODE 层核对。

## 尚未验证

- 跨机器场景、长时间断线重连压力
- `fit_width`/`fit_height` 的实际打印视觉效果
- Office COM 激活卡死、宏文档、LibreOffice 超时
- CUPS 逐格式打印、系统队列追踪、macOS/Linux 真实设备
- 真实公网复杂页面版面正确性
- DNS 重绑定攻击、浏览器直连绕过代理
- 代码签名、Windows 签名后覆盖升级
- 0.2.0 → 0.2.1 客户端实机自动升级（发布物已就绪）
- Linux deb/rpm 打包与 systemd 加固
