# 正式发布流程

正式发布必须完成 GitHub Release、Gitee Release、NogiNogi 下载页、蓝奏云及 Netlify 下载页镜像同步。仅推送 main 或上传单一来源不算发布完成。

1. 核对 CN、RT、OT 的功能范围、版本和 Windows 文件属性。通用修复必须检查 OT 是否同步，并保留 OT 的语言和资源差异。
2. 准备更新公告；用户要求先确认公告时，使用用户最后确认的文字后再发布。两个 `release-notes-current.txt`、ZIP 内公告、三个更新清单和下载页公告应一致。
3. 执行后端测试、前端类型检查、职业 KPI（含 `verify:lancer-kpi`）、战斗记录及本次改动相关回归；OT 还需通过台服资源和术语检查。
4. 推送源码到 main，通过 `Release Dilmeter` 工作流发布版本。手动触发时使用 main 和不带 v 的版本号，避免同时推送标签导致重复构建。
5. 工作流完成后下载最终的三个 ZIP 和三个 JSON，以 GitHub Release 最终产物为准，核对版本、文件大小、SHA-256 及 ZIP 内容。后续镜像必须使用同一批文件，不能混用本地或另一轮构建产物。
6. 先完成所有渠道的文件上传，再调整下载页。核对 GitHub 正式版的三个主包和晓晓语音附加包及各自清单。将同一批主包同步到 Gitee，完成免登录下载、SHA-256 和公开更新清单核验。Gitee 与蓝奏云可以并行上传。
7. 打开 [蓝奏云管理页](https://pc.woozooo.com/mydisk.php)，在已登录账户中新建与版本对应的目录（例如 `Dilmeter_v1_6_11`），上传三个主包及语音附加包。保留旧版本目录，不上传源码、日志或用户配置。取得四个文件和版本文件夹的公开分享链接及提取码（如有），核对上传状态、公开目录、文件名和大小。蓝奏云无需回下载，也不对蓝奏云副本做下载哈希验证。登录或验证码由用户完成。
8. 确认上述上传和核验全部完成后，才在 `gearscan/downloads/` 同步四个 ZIP 和清单，随后一次更新公告、版本、大小、链接和提取码。站内清单的 `url` 指向站内 ZIP，大小和 SHA-256 与 GitHub 相同。每个版本卡片添加独立的“蓝奏云备用下载”链接及版本标记。有密码时在链接旁明示。使用公开分享链接，不使用管理页地址。上传未完成时保留线上下载页和镜像原样。
9. 执行 `npm run verify:dilmeter-downloads`，检查公告、版本、大小、哈希、蓝奏云链接及新版本出现时隐藏旧版网盘入口的行为。将下载站变更推送 main，等待部署成功，核实 [线上下载页](https://gear.noginogi.sbs/downloads/) 和主站公开下载，再更新 Netlify 页面镜像。
10. 发布结果记录源码提交、Release、下载站部署及蓝奏云分享链接。网盘上传或站点部署失败时明确说明未完成项，修复后补齐。

蓝奏云分享链接仅用于用户手动备用下载，不可写入客户端更新清单的 `url`，因为分享页不是 ZIP 直链。不得在仓库、工作流或发布记录中保存账户 Cookie、密码或其他登录凭证。

## GitHub 与 Gitee 双端发布（1.6.4 起）

- 正式工作流发布 GitHub 产物后，运行 `scripts/sync-gitee-release.py`，把同一批最终 CN、RT、OT ZIP 同步到公开仓库 `kidmao100/dilmeter-releases`。仅同步本次版本，不补传历史版本。
- 令牌只从 GitHub Actions 加密 Secret `GITEE_ACCESS_TOKEN` 或本地 `--token-file` 读取；不可写入源码、下载清单、命令行参数或日志。令牌文件必须留在仓库外。
- 脚本先核验三个 ZIP 的版本、大小、SHA-256 和公告，再创建预发布、上传附件；三个附件均通过免登录实际下载及哈希核对后，才转为正式版并更新 `master/latest/DilmeterCN.json`、`DilmeterRT.json`、`DilmeterOT.json`。清单必须填写 Gitee 返回的公开 ZIP 下载地址。
- Gitee 失败时不得宣称双端发布完成。使用 GitHub 最终产物重试同一脚本；禁止重新构建另一批 ZIP 冒充同一版本。脚本复用已有附件并验证，不覆盖同名文件。
- 云端跨境上传超时时，可在本机使用仓库外令牌文件续传；随后手动触发 `Sync existing release to Gitee` 工作流，填写同一个版本号，只下载和核验既有正式包，不重新构建或覆盖 GitHub 产物。
- 客户端提供自动、GitHub 优先、Gitee 优先。自动模式依次尝试 GitHub、Gitee、下载站；检查清单超时、下载失败或持续过慢会换源。备用源的版本、大小、SHA-256 必须与已选更新一致，避免下载尚未同步的旧包。
- 发布记录包含 Gitee 版本页、免登录下载验证结果及三个公开更新清单。首次升级到 1.6.4 后才启用新的来源选择和自动换源逻辑。

## 仅发布 OT 修复版

仅更新 OT 时，保留 CN、RT 的原公告、程序和清单。以下步骤以 [1.6.11fix](release-ot-1.6.11fix.md) 为例。

1. 更新 OT 公告和版本信息，在 main 上运行 `Release OT Hotfix`。基准版为 `v1.6.11`，显示版本为 `1.6.11fix`，标签为 `ot-v1.6.11fix`。清单比较版本为 `1.6.12-otfix.1`，使旧版能发现更新，修复版也能升级到后续的 1.6.12 正式版。
2. 工作流只构建 OT，从基准版复制 CN、RT 和语音附加包及各自清单，并逐个核验。GitHub 发布后运行 `Sync existing release to Gitee`，版本参数填写完整标签 `ot-v1.6.11fix`。核验三个公开 ZIP，仅更新 OT 清单。
3. 蓝奏云、主站和镜像仍按上述流程同步。下载页逐项显示版本及对应公告，确认 CN 和 RT 原有清单保持不变。

## Netlify 下载页镜像

镜像地址为 https://noginogi-downloads.netlify.app/downloads/ ，只展示页面与 gear / GitHub / 蓝奏云链接，不托管或代理安装包。每次正式版的主站下载页部署并核实后，执行 `scripts/build-download-mirror.py`，再按 [镜像维护记录](netlify-download-mirror.md) 上传页面并检查版本、链接和公开访问。不得将整个 artifacts、仓库、安装包、抓包或登录信息作为发布目录。

## 可选晓晓语音附加包（1.6.3 起）

- `scripts/package-edge-tts-addon.py` 按 `scripts/edge-tts-addon/lock.json` 构建独立的 Windows x64 ZIP；Release 工作流同时上传附加包及其大小/SHA-256 清单，不混入 CN、RT、OT 主包。
- 正式发布时同样下载 GitHub Release 的最终附加包和清单，核验后先上传到本次蓝奏云目录，全部渠道上传完成后再同步到下载站，下载页标注“可选：自定义晓晓语音制作”“Windows 10/11 64 位”“软件 1.6.3 起支持”。下载地址和蓝奏云链接须核实后填写，不能预先添加不存在的链接。
- 保留包内使用说明、第三方许可、edge-tts 原始源码和组件锁定清单。使用附加包的实际解压目录运行 `TestEdgeTTSAddonIntegration`；常规构建验证不依赖 Microsoft 在线服务，发布前另外执行联网生成检查。
- 更新依赖时修改锁定版本、官方下载地址和 SHA-256，并提升独立的 `addonVersion`。客户端更新不会自动更新附加包，玩家关闭软件后替换 `addons/edge-tts` 即可。

## 战斗伤害解码

- CN149 实时伤害支持扣血估算和原始解码。首次运行默认使用扣血估算，之后记住用户选择。扣血估算可能少计或漏计，含估算的记录须保留标记。选择原始伤害后先确认使用风险，再复制设备码交给作者，粘贴收到的单个激活码。
- 遇到协议升级，先报告证据和影响，再尝试解码。至少核对包号、编码标记、字段长度、解码结果以及旧包和延迟伤害的回归。验证失败时报告具体原因，保留成功解析的记录，跳过失败的伤害记录。
- 在 `cn-rt/` 执行 `go run ./tools/cn149key -device "<设备码>"`，从作者 Windows 账户的 `%LOCALAPPDATA%\Dilmeter\private\cn149-damage.json` 为收到的设备码签发一个加密激活码。设备码包含公钥，激活码仅能由创建该设备码的 Windows 账户解开。命令行模式只显示输出目录。省略 `-device` 时为作者当前账户签发本机测试码。作者也可使用独立的 Windows 激活码生成器，双击后粘贴玩家设备码，生成的文本保存在当前账户的私有配置目录。
- 用户在 Dilmeter 内导入后立即启用原始伤害。导入的参数由当前 Windows 用户的 DPAPI 保护，保存为 `%LOCALAPPDATA%\Dilmeter\private\cn149-damage.dpapi`。设备私钥同样由 DPAPI 保存为 `cn149-device.dpapi`。应用仍可读取旧的私有 JSON 配置。回归验证应覆盖输入正确、输入错误、设备不匹配、重启和默认扣血估算。
- GitHub、Gitee、公开构建产物和下载镜像只包含解码代码和使用合成参数的测试。实际 KEY、IV、私有配置和抓包在本机保管。发布前检查源码、构建日志、EXE 和 ZIP，确认真实参数没有随制品发布。
