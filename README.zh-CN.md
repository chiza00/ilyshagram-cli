# igcli：终端里的 IlyshaGram

[English](README.md) | [Русский](README.ru.md) | [简体中文](README.zh-CN.md)

> 这是 [README.md](README.md) 的简体中文翻译，对应提交 `bfe07cb`。如果译文与英文版有分歧，以英文版为准。本译文还没有母语者校对，发现错误请开 issue。

`igcli` 是 IlyshaGram 的终端客户端。它用真正的 MTProto 连接私有服务器，协议与 Telegram Desktop、Android 和 Web 相同，因此能看到聊天、群组、频道、媒体和实时更新，而不是裁剪过的 HTTP 信息流。

服务器：**IlyshaGram** (`26.97.4.152`)。

| 用途 | 地址 |
| --- | --- |
| MTProto（`igcli` 连接这里） | `26.97.4.152:2398` |
| IlyshaGram 公共 Web 服务器 | `26.97.4.152:2401` |
| LunaX / fragment 商店 | `26.97.4.152:8080` |

端口 **2401** 是公开链接的 Web 服务器，不处理 MTProto。客户端连接 **2398**，并从 `http://26.97.4.152:2398/owpengram/server-info` 读取 RSA 公钥和主 DC，服务器更换密钥后不需要重新编译客户端。

服务器位于 Radmin VPN 网络中。启动前请确认 Radmin VPN 已连接，并且 `26.97.4.152` 可以 ping 通。

<a id="installation"></a>
<a id="быстрый-старт"></a>
## 快速开始

```powershell
igcli
```

命令可以在任何目录运行：程序安装在 `%LOCALAPPDATA%\Programs\IlyshaGram`，并且已加入用户 `PATH`。如果终端在安装前就已打开，请新开一个终端。

第一次启动：

1. 输入带国家代码的手机号，例如 `+79991234567`。
2. 输入 IlyshaGram 服务器发送的登录码。
3. 如果账号启用了云密码，输入密码。
4. 如果服务器上还没有这个号码，`igcli` 会要求名字并创建账号。

登录码由 IlyshaGram 服务器发出：可能是服务器运营商的短信、LunaX 消息，或者管理员开启开发模式后的固定码。如果收不到，请向服务器管理员确认发送方式。

也支持二维码登录：在手机号界面按 `Esc`，会显示供另一个 IlyshaGram 客户端扫描的二维码。

<a id="что-умеет"></a>
## 功能

- 聊天、群组、超级群组、频道和论坛。
- Telegram 文件夹（云端过滤器）、归档、置顶聊天和静音。
- 回复、表情回应、编辑、删除、转发和置顶消息。
- 与服务器同步的草稿、未读状态和已读标记。
- 实时更新：新消息、编辑、删除、输入状态和在线状态。
- 按聊天和按全部历史记录搜索。
- 用户和频道资料、头像、简介和 username。
- 自己的资料：查看并修改名字、简介和 username；查看自己和他人的礼物与 NFT。
- 通过权限控制的 Python 插件：`g p` 菜单，可以读取聊天、历史和资料。
- 照片、文档、贴纸、GIF、语音、视频和相册。照片直接在终端里绘制（Kitty/Ghostty/iTerm2 为完整质量，其他终端使用块状图形）。
- 附件：照片、文件、相册和说明文字；下载并打开文件。
- 桌面通知、主题和 `,` 中的设置。
- 面向脚本和 AI 代理的 CLI：`igcli chats`、`igcli show`、`igcli send`、`igcli search`、`igcli topics`。
- 后台守护进程（`igcli daemon install`），无需打开窗口也能保持账号在线。

暂时没有（终端和服务器的限制）：语音和视频通话、秘密聊天、完整的快拍界面和 Premium 商店。日常 Telegram 的其他功能，包括聊天、媒体、搜索、礼物和聊天管理，都可以使用。

<a id="горячие-клавиши"></a>
## 快捷键

| 按键 | 操作 |
| --- | --- |
| `1` / `2` / `0` | 聊天 / 输入框 / 文件夹 |
| `j` `k`、`↓` `↑` | 在聊天和消息之间移动 |
| `Enter` | 打开聊天 / 回复 |
| `i` | 在聊天中输入 |
| `r` | 回复消息 |
| `e` | 编辑 |
| `d` | 删除 |
| `f` | 转发 |
| `y` | 复制文本 |
| `s` | 下载附件 |
| `u` | 附加文件 |
| `/` | 搜索 |
| `?` | 所有快捷键 |
| `,` | 设置 |
| `g m` | 自己的资料 |
| `g p` | 插件 |
| `q` | 退出 |

完整列表见 `docs/keybindings.md`，或在客户端内按 `?`。

<a id="конфигурация"></a>
## 配置

文件：`~/.config/igcli/config.yml`（Windows 上是 `C:\Users\<你>\.config\igcli\config.yml`）。

```yaml
telegram:
  server: 26.97.4.152:2398
  api_id: 0          # 0 表示使用内置应用密钥
  api_hash: ""

proxy:
  type: direct       # IlyshaGram 可以通过 Radmin VPN 直接访问
```

会话、本地数据库和缓存位于 `~/.local/state/igcli/`。日志是 `~/.local/state/igcli/igcli.log`。使用 `-e` 启动会记录调试事件。

要连接另一台服务器，把 `telegram.server` 改成它的 MTProto `host:port`。客户端会下载 `/owpengram/server-info` 并使用最新的 RSA 公钥。服务器暂时不可用时，使用内置的 IlyshaGram 公钥。

<a id="cli"></a>
## CLI

这些命令作用于正在运行的 `igcli` 或守护进程所持有的账号：

```powershell
igcli chats --unread
igcli show me --limit 5
igcli send me "你好"
igcli search "报告" --json
igcli fragment          # 在浏览器中打开 LunaX 商店
igcli plugins           # 列出已安装的插件
```

添加 `--json` 可以得到供脚本使用的 JSON Lines。完整约定见 `docs/cli.md`。

网站和文档：[概览](site/index.html)、[客户端指南](site/docs.html)、[插件指南](site/plugins.html)。

<a id="сборка-из-исходников"></a>
## 从源码构建

需要 Go 1.26+。

```powershell
go build -trimpath -ldflags "-s -w -X github.com/ilyashagram/igcli/internal/version.Version=1.0.0" -o igcli.exe ./cmd/igcli
```

安装到 `PATH`（Windows）：

```powershell
.\scripts\install-windows.ps1
```

<a id="безопасность"></a>
## 安全

`session.json` 是账号的访问密钥。不要把它提交到仓库或交给别人。退出账号：按 `,`，选择 Log out，服务器上的会话也会被撤销。

<a id="благодарности-и-лицензия"></a>
## 致谢和许可证

项目源自开源 TUI 客户端 [`tele`](https://github.com/sorokin-vladimir/tele)（GPL-3.0），它基于 [gotd/td](https://github.com/gotd/td) 和 [Bubble Tea](https://github.com/charmbracelet/bubbletea)。`igcli` 增加了 IlyshaGram 私有服务器连接、RSA 公钥、注册和品牌。

许可证：**GPL-3.0**，见 [LICENSE](LICENSE)。分发二进制时，这个分支的源代码必须保持可用。
