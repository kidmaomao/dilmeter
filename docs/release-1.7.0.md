# Dilmeter 1.7.0 发布记录

2026 年 12 月 22 日（香港时间）发布 CN、RT 和 OT 三版。晓晓语音附加包沿用 1.0.0。

## 本次公告

```text
Dilmeter v1.7.0 更新公告
【新增技能时间轴提醒】
- 可自定义技能顺序、优先级和连招。快捷键仅用于显示，可以留空。
- 已就绪但暂时跳过的技能会在 0 号位逐个展开，用银灰色边框标记，各自显示空置时间。补放后，对应图标会移出 0 号位。
- 备用技能会像手牌一样叠放在 0 号位下方，冷却结束后各自亮起。使用备用技能不打乱主攻顺序。
- Buff 单独显示一行，支持提前续期提醒。可读取角色状态，也可手动设置施放后的持续时间。
- 支持向左、向右、向上、向下排列，共用覆盖层的透明度和 DPI 设置。
- 可开启「击杀后结算」，在击杀 Boss 后查看完成度、最高连击和评级。
时间轴默认关闭。 进入「提醒设置 → 时间轴提醒」，可先预览示例，或点「从技能 CD 添加」导入已启用的技能。调整好编排后，勾选「启用提醒」并保存。
【技能冷却与提醒修复】
- 修复魔法封锁等技能连续对同一目标施放时，偶尔未重新计时的问题。
- 改善三王环绕球有提示音却看不到倒计时图标的情况。刷新提醒设置时保留剩余时间。
- 优化连击、星尘轰击和爆闪的触发来源推算。尘土之箭等持续伤害按每次命中分别判断。无法可靠区分时标记为「来源不明」，总伤害和命中次数照常统计。
```

## 版本和升级核验

- [发布提交](https://github.com/kidmaomao/dilmeter/commit/63418dc05bb2a4e93eaab7f9f3b19dc02e6f8564)通过[持续集成检查](https://github.com/kidmaomao/dilmeter/actions/runs/50943668381)。三版的 Windows 文件版本为 `1.7.0.0`，更新清单中的 `version` 和 `displayVersion` 均为 `1.7.0`。已核对 ZIP 文件列表、完整性、使用说明、包内公告和更新清单。
- 三版 Go 测试和两套前端共 49 项检查通过，覆盖类型、战斗记录、职业 KPI、技能冷却、触发来源、提醒预览和台服资源与术语。三版均通过语音附加包本地集成测试。环绕球的全屏实战表现仍需现场验证。
- 以 1.6.12fix 的三个正式包为起点，在临时目录用客户端更新逻辑读取线上清单、下载并校验 1.7.0，逐版验证安装、公告更新、测试配置保留、重复更新判断和回滚。CN 通过 GitHub 完成，OT 通过主站完成。RT 选用 Gitee 优先时，本机访问公开清单的重定向地址时连接被重置，客户端自动切换到 GitHub 并完成升级。

## 分发渠道

- [GitHub 正式版](https://github.com/kidmaomao/dilmeter/releases/tag/v1.7.0)已设为最新版。[发布工作流](https://github.com/kidmaomao/dilmeter/actions/runs/50943671857)完成构建和 GitHub 发布，随后在向 Gitee 上传时超时。GitHub 的四个 ZIP 和四份清单均已免登录下载并核对 SHA-256。
- [Gitee 正式版](https://gitee.com/kidmao100/dilmeter-releases/releases/tag/v1.7.0)通过网页补传 GitHub 的三个主包。[续传工作流](https://github.com/kidmaomao/dilmeter/actions/runs/50946421837/attempts/2)首次校验 RT 附件时未通过，重试后通过三个附件的免登录下载和 SHA-256 核对，再发布并回读 [CN](https://gitee.com/kidmao100/dilmeter-releases/raw/master/latest/DilmeterCN.json)、[RT](https://gitee.com/kidmao100/dilmeter-releases/raw/master/latest/DilmeterRT.json)、[OT](https://gitee.com/kidmao100/dilmeter-releases/raw/master/latest/DilmeterOT.json) 清单。本机另行免登录下载了三个附件，核对哈希，并通过 Gitee 公开仓库接口逐项比对清单。
- [蓝奏云公开目录](https://wwbnq.lanzouq.com/b01gikq4wj)的提取码为 `a84d`。已用提取码打开公开目录，核对四个文件的名称、显示大小和分享链接。
- [主站下载页](https://gear.noginogi.sbs/downloads/)对应[下载站提交](https://github.com/kidmaomao/gearscan/commit/2994eeb661d3cb84f58edaf7f57c5fa5b353cfdd)和[生产部署](https://vercel.com/kidmaomaos-projects/gearscan/7rPtF55w5PLi2FeKDTP4XZiV8jcV)。[下载页检查](https://github.com/kidmaomao/gearscan/actions/runs/50947202267)通过。公开下载中断后重试成功，四个 ZIP 的字节数和 SHA-256 与 GitHub 一致。已核对四份清单的内容、公告、下载入口、提取码和新版发布时隐藏旧链接的行为。
- [Netlify 镜像](https://noginogi-downloads.netlify.app/downloads/)的[生产部署](https://app.netlify.com/projects/noginogi-downloads/deploys/6b29d67014613ca74c090935)仅含九个页面、资源和路由文件。公开页面返回 HTTP 200，四个 ZIP 路径均返回 HTTP 302 并指向主站对应文件。

## 正式文件

| 文件 | 字节数 | SHA-256 | 蓝奏云和提取码 |
| --- | ---: | --- | --- |
| DilmeterCN.zip | 21059538 | `40a12105813aea5453c343dc0c247e8bc3aba4a9b72d748f502fc503142e1c9f` | [下载](https://wwbnq.lanzouq.com/iZ84V4kgai9i)（6ud7） |
| DilmeterRT.zip | 21152508 | `bc84ca6236c7bef6d80ec854997665a774b0307c7a27d8f5b918089e9ee80784` | [下载](https://wwbnq.lanzouq.com/i6pw94kgaiih)（6807） |
| DilmeterOT.zip | 21530035 | `19bfb96a18d11af838262e77f08e53adec4b8f20691000c3d0570d2508fe02ba` | [下载](https://wwbnq.lanzouq.com/iqW6t4kgaipe)（ed45） |
| Dilmeter-EdgeTTS-Addon-v1.0.0-win-x64.zip | 12704285 | `76ff5d87290ef55eab6b9e09098f7e02228da9b9c5c3cb605cf478e170243bb7` | [下载](https://wwbnq.lanzouq.com/isJgx4kgaish)（3dd8） |
