# Dilmeter 1.6.9 发布记录

2026-12-09（香港时间）发布。此次修复适配 12 月 9 日游戏更新后的伤害数据格式。正式公告为「修复版本更新」。

## 构建与回归

- CN、带 `dilmeter_rt` 标签的 RT 和 OT 完整 Go 测试通过。使用 12 月 9 日抓包回放复核普通和延迟伤害。
- 前端类型检查、职业 KPI（含长枪）、战斗记录和本次伤害相关回归通过。OT 台服资源和术语检查通过。
- 三个 GitHub 正式包的程序版本和产品版本均为 `1.6.9.0`。ZIP 完整性、包内公告、大小和 SHA-256 已核对。

## 发布渠道

- 源码提交 `b4a0387ffc0e15229e108d6558ecd781a2704502`。最终 ZIP 和清单由正式构建产出。 [源码提交](https://github.com/kidmaomao/dilmeter/commit/b4a0387ffc0e15229e108d6558ecd781a2704502) · [正式构建](https://github.com/kidmaomao/dilmeter/actions/runs/48298674603) · [GitHub Release](https://github.com/kidmaomao/dilmeter/releases/tag/v1.6.9)
- 通过 Edge 补传同一批 CN、RT、OT ZIP。三个附件经免登录下载和 SHA-256 核对后转为正式版。三份公开清单的版本、公告、大小、SHA-256 和 ZIP 地址均已复核。 [Gitee Release](https://gitee.com/kidmao100/dilmeter-releases/releases/tag/v1.6.9) · [续传工作流](https://github.com/kidmaomao/dilmeter/actions/runs/48305135773) · [CN 清单](https://gitee.com/kidmao100/dilmeter-releases/raw/master/latest/DilmeterCN.json) · [RT 清单](https://gitee.com/kidmao100/dilmeter-releases/raw/master/latest/DilmeterRT.json) · [OT 清单](https://gitee.com/kidmao100/dilmeter-releases/raw/master/latest/DilmeterOT.json)
- 主站已更新至 1.6.9。下载页与提交内容一致，站内更新清单、三个公开安装包及语音附加包均已校验。GitHub deployment ID 为 `8409777689`。 [主站下载页](https://gear.noginogi.sbs/downloads/) · [下载页提交](https://github.com/kidmaomao/gearscan/commit/c7d426f6f9c403c6d350c60130deba944e8aeb64) · [站点检查](https://github.com/kidmaomao/gearscan/actions/runs/48305005610) · [Vercel 生产部署](https://vercel.com/kidmaomaos-projects/gearscan/CKzagMFFMDytoBaeBQeGYJiFmR7M)
- Netlify 生产部署 `6b194e33ccb51ee2f513659c`。公开页面与部署文件一致，三个安装包和语音附加包的旧 ZIP 路径均以 HTTP 302 跳转主站。 [Netlify 下载镜像](https://noginogi-downloads.netlify.app/downloads/) · [生产部署](https://app.netlify.com/projects/noginogi-downloads/deploys/6b194e33ccb51ee2f513659c)
- 蓝奏云版本目录 `Dilmeter_v1_6_9` 的提取码为 `5mf8`。已核对公开目录的四个文件名和大小，并实际下载 CN 包验证 SHA-256。文件分享链接和提取码已写入两处下载页。 [蓝奏云公开目录](https://wwbnq.lanzouq.com/b01gijjrxa)

## 最终文件

| 文件 | 字节数 | SHA-256 | 蓝奏云和提取码 |
| --- | ---: | --- | --- |
| DilmeterCN.zip | 20956129 | `3485c2e73f1e5dd719c606924d15cd809fc07e00dc4e441bad3bdaac0b329f44` | [下载](https://wwbnq.lanzouq.com/ihBPL4j4tt5g)（34o3） |
| DilmeterRT.zip | 21050381 | `5af3ffcaf57f1e75ae0cd619541c07f9564883fe81cf3ebebe523e48485b360e` | [下载](https://wwbnq.lanzouq.com/iVHqg4j4tuhe)（erkj） |
| DilmeterOT.zip | 21427819 | `f5bcc5f8cbcad3bdc225a1f4e03b3908ee027104830f64316d27a90ec8d61155` | [下载](https://wwbnq.lanzouq.com/i8s3t4j4tvbe)（hmyd） |
| Dilmeter-EdgeTTS-Addon-v1.0.0-win-x64.zip | 12704285 | `76ff5d87290ef55eab6b9e09098f7e02228da9b9c5c3cb605cf478e170243bb7` | [下载](https://wwbnq.lanzouq.com/izsKo4j4tvve)（amb8） |
