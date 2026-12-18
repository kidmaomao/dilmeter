# Dilmeter 1.6.12 发布记录

2026 年 12 月 19 日（香港时间）发布 CN、RT 和 OT 1.6.12。晓晓语音附加包沿用 1.0.0。

## 本次公告

Dilmeter v1.6.12 公告
- 双演提醒与记录，本人或队友开奏时可提前提醒，生效后显示攻击力加成百分比和剩余时间。
- 圣光颂唱者的战斗分析新增「战场的震慑」生效次数和时长。
- 点击团队近期 DPS 峰值，可查看「万钧之力」和「战场的震慑」覆盖的角色、命中次数与伤害。
- 技能分析中的连击、星尘轰击和爆闪支持点击展开，查看各触发技能贡献的次数、伤害占比和单次最高伤害等明细。触发来源按命中记录推算。
- 托亚灵震爆、烬火引燃可分别设置为就绪后持续显示至消耗，或仅闪一次。
- 改进迅游等加速器的连接识别，修复部分用户开启「加速器兼容」后仍无法监测的问题。
- 优化原始伤害激活流程。可通过 QQ 或 Discord的机器人，复制设备码时自动带上 /解码 指令。

## 构建与升级验证

- [源码与标签](https://github.com/kidmaomao/dilmeter/commit/e3eca016075e8a6d3607cb6be13ca3697b6d80dd)通过[三版构建检查](https://github.com/kidmaomao/dilmeter/actions/runs/50350474742)。三个程序的 Windows 文件版本和产品版本均为 1.6.12.0。已核对两个公告文件、GitHub 发行说明、包内公告、更新清单与下载页的七项内容。
- 本地通过三版 Go 测试、两套前端类型检查和 54 项前端检查，覆盖战斗分析、提醒、激活保存、台服资源和术语。用 Npcap 实测本机代理的两条连接共用端口，确认程序选中收到合成游戏数据的回环连接。语音附加包联网测试列出 306 个音色并生成 22,896 字节的音频。
- 用 OT 1.6.11fix 正式包及该版本的更新代码，从 GitHub 和主站分别读取清单并下载 OT 1.6.12，在临时目录校验 SHA-256、解压、替换程序和核对设置。旧版比较版本为 `1.6.12-otfix.1`，能识别 1.6.12 正式版。新版本不重复提示，也不会回退到旧修复版。安装器沿用原程序文件名，实际版本以应用内显示为准。未替换用户正在使用的程序。
- Gitee 优先测试时，本机访问清单的重定向地址遇到连接重置，更新程序自动切换至 GitHub 并成功安装。云端同步工作流通过三份公开清单校验，本地也从 Gitee 的公开仓库接口比对了清单。

## 发布与核验

- [GitHub 正式版](https://github.com/kidmaomao/dilmeter/releases/tag/v1.6.12)由[发布工作流](https://github.com/kidmaomao/dilmeter/actions/runs/50350473186)构建。下载并核验八个正式文件，核对公告、文件名、大小、哈希和程序版本，再从 latest 入口验证公开下载。检查变更、构建日志与压缩包，未发现个人激活配置或抓包样本。
- [Gitee 正式版](https://gitee.com/kidmao100/dilmeter-releases/releases/tag/v1.6.12)首次云端上传超时。通过 Edge 补传同一批三个 ZIP 后，[独立同步任务](https://github.com/kidmaomao/dilmeter/actions/runs/50353152569)完成免登录下载、哈希核验和[CN](https://gitee.com/kidmao100/dilmeter-releases/raw/master/latest/DilmeterCN.json)、[RT](https://gitee.com/kidmao100/dilmeter-releases/raw/master/latest/DilmeterRT.json)、[OT](https://gitee.com/kidmao100/dilmeter-releases/raw/master/latest/DilmeterOT.json) 清单更新。本地独立下载三个公开附件并与 GitHub 正式包核对。
- [蓝奏云目录](https://wwbnq.lanzouq.com/b01gikgdta) `Dilmeter_v1_6_12` 提取码为 `h2oi`。已核对公开目录列出的四个文件名、显示大小和分享链接。未从蓝奏云回下载。
- [主站下载页](https://gear.noginogi.sbs/downloads/)已同步一份公告、四个包与清单，公开下载与 GitHub SHA-256 一致。[下载站提交](https://github.com/kidmaomao/gearscan/commit/ae974e17d094d3c0798a1826d6be5fd1fd365b7c)通过[自动检查](https://github.com/kidmaomao/gearscan/actions/runs/50353724894)并完成 [Vercel 生产部署](https://vercel.com/kidmaomaos-projects/gearscan/AXKKBgqnkgyte9Xigbi2sjrcXrvq)，部署记录为 `8670511005`。
- [Netlify 镜像](https://noginogi-downloads.netlify.app/downloads/)的[生产部署](https://app.netlify.com/projects/noginogi-downloads/deploys/6b2572c844be90bde83a9215)仅包含九个静态文件。页面返回 HTTP 200，公告和下载入口已核对，四个 ZIP 路径均以 HTTP 302 跳转主站。

## 正式文件

| 文件 | 字节数 | SHA-256 | 蓝奏云和提取码 |
| --- | ---: | --- | --- |
| DilmeterCN.zip | 21017320 | `f52c3d564101a64caa0b8fd59215ea4921b7d8bb35afdfe22a8dfa8fcf0fc3c9` | [下载](https://wwbnq.lanzouq.com/ik3nL4k71ita)（fbvg） |
| DilmeterRT.zip | 21114044 | `78d75569ec8e63b8810c38d33376a0016a2d41bc4c9d97bea5d7761c5b6191ca` | [下载](https://wwbnq.lanzouq.com/iDf6t4k71j6d)（4zbk） |
| DilmeterOT.zip | 21490463 | `17f1c1c217f789d830d25545221de0a48b398ed3cb11790f907084c2470ff9d1` | [下载](https://wwbnq.lanzouq.com/iCx4G4k71jmj)（bh56） |
| Dilmeter-EdgeTTS-Addon-v1.0.0-win-x64.zip | 12704285 | `76ff5d87290ef55eab6b9e09098f7e02228da9b9c5c3cb605cf478e170243bb7` | [下载](https://wwbnq.lanzouq.com/iUhgy4k71jxa)（4zc8） |
