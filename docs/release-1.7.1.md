# Dilmeter 1.7.1 发布记录

2026 年 12 月 24 日（香港时间）发布 CN、RT 和 OT。晓晓语音附加包沿用 1.0.0。

## 更新公告

```text
【技能时间轴】
- 拖动技能或点击箭头调整优先级，越靠前越优先。连招按起手技排序，每招可单独设置 1～99 次，例如「水炮 ×1 → 穿心箭 ×3」，也可设置整组循环次数。
- 同一主攻可以重复加入连招。点「再加一次」追加技能。
- 备用技能呈扇形展开，就绪后各自亮起。新增连按、过卡、收招和抽取备用牌的动画。
【时间轴音效与 Buff 提醒】
- 每个技能可单独设置施放和就绪音效，普通 CD 技能支持提前提醒。可选内置音效、自定义 MP3／WAV，或用「语音制作」生成提示语音。
- 每个 Buff 可分别设置待补和续期音效，自选主题色及简洁、音符、风羽、法阵、盾纹五种样式。
【新增庆典料理提醒】
- 在「提醒设置 → 庆典料理」启用提醒并保存，保持「显示 Buff/技能」开启。橘猫厨师会显示剩余时间，从「吃撑了」一路变到「快饿死了」。重吃后重新计时。
- 放置人请在启动软件后、摆桌前切换一次装备或回音石，再换回要用的配置，以便识别回音加成。
- 吃饭人第一口未识别等级时，暂按 30 分钟估算。看到「再吃一口」时，请再吃同一桌，帮助识别普通庆典（20 分钟）或高级庆典（30 分钟）。
- 队友的回音加成无法直接读取。「回音参考」可选填 0～600 秒，只在气泡中显示。比如高级庆典手填 600 秒，主倒计时仍为「≈30:00」，气泡显示「回音 +10:00」。只有实际识别到的加成才计入自动倒计时。
- 「≈」表示估算。基础时间走完后图标会隐藏，收到游戏的临期提示时会再次显示最后 1 分钟。
【多尔卡提醒】
- 「多尔卡精通」可分别设置弹窗和音效阈值。默认低于 5 点立即弹窗，持续低于 3 点满 0.5 秒才播放提示音，期间恢复到 3 点就取消提示音。
- 音效默认冷却 10 秒。持续不足只响一次，冷却期间再次跌破不会补播。延迟和冷却均可设为 0。
【问题修复】
- 修复选择自定义音效时，轻微移动鼠标可能导致文件选择窗口无法打开的问题。
```

## 构建和升级核验

- [源码提交](https://github.com/kidmaomao/dilmeter/commit/538867b8b20096fcbecf9fc40a062ced378285a7)通过[持续集成检查](https://github.com/kidmaomao/dilmeter/actions/runs/51380634537)。三个主包的 Windows 文件版本均为 `1.7.1.0`，清单中的 `version` 和 `displayVersion` 均为 `1.7.1`。已核对文件名、包内文件、说明、公告和清单。
- 三版 Go 测试、两套前端的 62 项构建和检查、三版晓晓语音附加包本地集成测试通过。双端料理记录回放中，放置人识别到 40 分钟。吃饭人的倒计时保持约 30 分钟，手填回音只改变气泡。
- 在临时目录从 1.7.0 正式包模拟升级，核对下载、安装、公告、配置保留、重复更新判断与回滚。CN 使用 GitHub，OT 使用主站。RT 设置为 Gitee 优先，本机访问清单的重定向域名时连接被重置，客户端自动切换至 GitHub 并完成升级。另验证 1.7.1-timeline.12 能识别本次更新。

## 发布渠道

- [GitHub 正式版](https://github.com/kidmaomao/dilmeter/releases/tag/v1.7.1)已设为最新版。[发布工作流](https://github.com/kidmaomao/dilmeter/actions/runs/51380635273)完成构建和 GitHub 发布，向 Gitee 上传时超时。GitHub 的四个 ZIP 和四份清单均已免登录下载并核对 SHA-256。
- [Gitee 正式版](https://gitee.com/kidmao100/dilmeter-releases/releases/tag/v1.7.1)补传同一批 GitHub 主包后，[续传工作流](https://github.com/kidmaomao/dilmeter/actions/runs/51382874478)完成免登录下载、SHA-256 核验和 [CN](https://gitee.com/kidmao100/dilmeter-releases/raw/master/latest/DilmeterCN.json)、[RT](https://gitee.com/kidmao100/dilmeter-releases/raw/master/latest/DilmeterRT.json)、[OT](https://gitee.com/kidmao100/dilmeter-releases/raw/master/latest/DilmeterOT.json) 清单回读。本机也已免登录下载三个附件，并通过公开仓库接口比对三份清单。
- [蓝奏云公开目录](https://wwbnq.lanzouq.com/b01gild74h)的提取码为 `d0uz`。已用提取码检查公开目录中四个文件的名称、显示大小和分享链接。
- [主站下载页](https://gear.noginogi.sbs/downloads/)对应[下载站提交](https://github.com/kidmaomao/gearscan/commit/abd6f52253689a057d8aa338be7571b89ec690f5)和[生产部署](https://vercel.com/kidmaomaos-projects/gearscan/CL4FxdhWVGG73geuhFdamic8bPfC)。[下载页检查](https://github.com/kidmaomao/gearscan/actions/runs/51383692572)通过。公开下载的四个 ZIP 均与 GitHub 的字节数和 SHA-256 一致。已核对公告、清单、下载入口和提取码。
- [Netlify 下载镜像](https://noginogi-downloads.netlify.app/downloads/)的[生产部署](https://app.netlify.com/projects/noginogi-downloads/deploys/6b2bf93bc7f091accde8dca5)包含九个页面、静态资源和路由文件。公开页面返回 HTTP 200，四个 ZIP 路径均通过 HTTP 302 指向主站对应文件。

## 正式文件

| 文件 | 字节数 | SHA-256 | 蓝奏云和提取码 |
| --- | ---: | --- | --- |
| DilmeterCN.zip | 22719393 | `bd1f3ce5481c4d5356ee29705ecd74e001a6eb6955dc2b6104202e626b546c67` | [下载](https://wwbnq.lanzouq.com/iQBNF4km8zpa)（dvi4） |
| DilmeterRT.zip | 22813640 | `cc5be10ad37ddf8472d86a4d8dfda1b9ee8e5244f232cdec6b2d2b53b049b872` | [下载](https://wwbnq.lanzouq.com/iiaa44km904f)（74b4） |
| DilmeterOT.zip | 23188392 | `0bdd6f47228d171eb298d01f49349487220cc17827f5c5bd016d65894584d568` | [下载](https://wwbnq.lanzouq.com/ixAe84km90fg)（674j） |
| Dilmeter-EdgeTTS-Addon-v1.0.0-win-x64.zip | 12704285 | `76ff5d87290ef55eab6b9e09098f7e02228da9b9c5c3cb605cf478e170243bb7` | [下载](https://wwbnq.lanzouq.com/iWUEv4km90kb)（1hyt） |
