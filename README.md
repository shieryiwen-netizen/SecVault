# SecVault · 安全设备账号保险库（Go 版）

面向网络/安全运维场景的**本地**账号密码管理工具。Go + Wails(WebView2) 开发，
打包为单个原生 exe，界面清新现代（浅色为主，可一键切换深色）。
所有数据 AES-256-GCM 加密存储在本机，**无任何网络功能**。

## 快速开始

1. 双击 `build/bin/SecVault.exe`
2. 首次使用设置**主密码**（至少 8 位，忘记后**没有任何找回手段**，请牢记）
3. 点「导入」选择现有账号 Excel/CSV，自动识别中文列名，确认映射后一键导入
4. 日常使用：搜索、复制（剪贴板自动倒计时清除）、双工具（体检/审计）随手可查

数据文件位置：`%LOCALAPPDATA%\SecVault\vault.enc`

## 功能

| 功能 | 说明 |
|------|------|
| 设备账号管理 | 设备名称、URL/IP、设备类型、账号、密码、分组、备注、改密日期 |
| **自定义字段** | 每条记录可自由添加字段（端口、SN、资产编号…），可标记“敏感”一并掩码 |
| 搜索过滤 | 全字段实时搜索（含自定义字段）+ 侧边栏分组过滤 |
| 密码生成器 | 长度/字符集可选、排除易混淆字符、强度实时评分 |
| 密码体检 | 弱密码、重复密码、纯数字、常见弱口令表、超期未改，按高危/中危/提醒分级 |
| Excel/CSV 导入 | 自动识别中文/英文列名（设备管理IP→URL、登录账号→账号…），可手动调整，带预览 |
| 导出 | 明文导出需二次风险确认 |
| 审计日志 | 解锁/增删改/复制/查看/导入导出全记录，随库加密保存 |
| 剪贴板防护 | 复制密码后倒计时自动恢复原剪贴板内容 |
| 自动锁定 | 无操作 5 分钟自动锁定（可设置） |
| 主题 | 浅色清新为主，右上角一键切换深色 |

## 安全设计

- 主密码 → PBKDF2-HMAC-SHA256（600,000 次迭代 + 随机盐）→ AES-256-GCM 全库加密
- GCM 认证标签防篡改：文件被改动会拒绝解密
- 原子写入 + 每次保存滚动保留 `.bak` 上一版
- 锁定后主密码与明文数据清出内存
- 审计白名单校验，前端无法伪造动作类型

### 诚实边界

- 防的是“明文 Excel 随手丢”级别风险；**防不了**键盘记录器、内存扫描木马
- 忘记主密码无法找回（设计使然）

## 开发与构建

环境要求：Go 1.25+（已装）、WebView2 运行时（Win10/11 自带）。**无需 Node**，
前端为原生 HTML/CSS/JS，直接嵌入二进制。

```bat
REM 拉取依赖（国内走 goproxy.cn）
go env -w GOPROXY=https://goproxy.cn,direct
go mod tidy

REM 单元测试
go test ./internal/vault/ -v

REM 开发运行（带控制台，便于看日志）
go build -o build\bin\SecVault-debug.exe .
SecVault-debug.exe

REM 正式打包（无控制台窗口）
go build -tags desktop,production -trimpath -ldflags "-s -w -H windowsgui" -o build\bin\SecVault.exe .
```

也可直接双击 `build.bat`。

## 图标与版本信息

exe 的图标、版本属性（右键→属性可见）与 DPI 感知清单由
[go-winres](https://github.com/tc-hib/go-winres) 依据项目根目录的
`winres.json` 生成（`rsrc_windows_*.syso`），`go build` 时自动嵌入。

**注意：图标必须放在资源 ID 3**（winres.json 里 `RT_GROUP_ICON` 的 `"#3"`）。
Wails 在 Windows 上按固定资源 ID 3 读取窗口/任务栏图标，放别的 ID 会出现
“exe 文件有图标、打开后窗口没有图标”的现象。

更换图标：替换 `build/icon.png`（透明背景，建议 256×256）后重新生成：

```bat
go install github.com/tc-hib/go-winres@latest
%USERPROFILE%\go\bin\go-winres.exe make --in winres.json
```

## 文件结构

```
main.go                    Wails 入口（嵌入前端资源）
app.go                     后端绑定层（前端经 window.go.main.App 调用）
internal/vault/crypto.go   PBKDF2 + AES-256-GCM、原子写盘
internal/vault/store.go    条目模型（含自定义字段）、审计、分组
internal/vault/pwdtools.go 生成器、强度评分、体检、弱口令库
internal/vault/excel.go    xlsx/csv 读写、列自动映射
frontend/dist/             前端（原生 HTML/CSS/JS，清新设计）
internal/vault/vault_test.go  单元测试
```

## 从源码定制

- 想改字段：`internal/vault/store.go` 的 `Entry` 结构 + `frontend/dist/assets/app.js`
  的表单（搜 `f-name`）+ `internal/vault/excel.go` 的列别名表
- 想改配色/风格：`frontend/dist/assets/style.css` 顶部 CSS 变量，一改全站生效
- 想加设备类型预设：`app.js` 里 `DEVICE_TYPES` 数组
