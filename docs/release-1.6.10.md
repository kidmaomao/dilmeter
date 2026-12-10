# Dilmeter 1.6.10 发布记录

2026-12-10（香港时间）发布到 GitHub，2026-12-11 完成 Gitee、蓝奏云及下载页同步。各渠道采用用户确认的 v1.6.10 公告。

## 构建与回归

- CN、带 `dilmeter_rt` 标签的 RT 和 OT 的 Go 测试通过。12 月 9 日抓包回放复核了原始解码和扣血估算。
- CN、OT 前端类型检查、职业 KPI（含长枪）、战斗记录与伤害回归通过。OT 的台服资源和术语检查通过。
- 三版正式 EXE 的文件版本和产品版本均为 `1.6.10.0`。源码和最终安装包通过私有数据检查。公告定稿后，使用同一批 EXE 更新了包内公告和清单，并从 GitHub 重下载核对。
- 晓晓语音附加包通过联网生成检查。最终附加包与上版的 SHA-256 一致。

## 发布渠道

- 正式构建基于 `3acc9d3643054fa88ebee0f7bdb3e26e0074f998`，定稿公告对应 `a692d870443aa29ae6ea468a504afd5d256c5443`。ZIP、公告、清单和哈希均已复核。 [源码提交](https://github.com/kidmaomao/dilmeter/commit/3acc9d3643054fa88ebee0f7bdb3e26e0074f998) · [公告提交](https://github.com/kidmaomao/dilmeter/commit/a692d870443aa29ae6ea468a504afd5d256c5443) · [正式构建](https://github.com/kidmaomao/dilmeter/actions/runs/48578574182) · [GitHub Release](https://github.com/kidmaomao/dilmeter/releases/tag/v1.6.10)
- 通过 Edge 续传 GitHub 最终的 CN、OT、RT 文件。三个包经实际免登录下载及 SHA-256 核对后转为正式版。三份公开清单的版本、公告、大小、SHA-256 和 ZIP 地址均已复核。 [Gitee Release](https://gitee.com/kidmao100/dilmeter-releases/releases/tag/v1.6.10) · [续传工作流](https://github.com/kidmaomao/dilmeter/actions/runs/48584512194) · [CN 清单](https://gitee.com/kidmao100/dilmeter-releases/raw/master/latest/DilmeterCN.json) · [OT 清单](https://gitee.com/kidmao100/dilmeter-releases/raw/master/latest/DilmeterOT.json) · [RT 清单](https://gitee.com/kidmao100/dilmeter-releases/raw/master/latest/DilmeterRT.json)
- 主站发布 v1.6.10，GitHub 部署 ID 为 `8446235627`。线上页面、三个清单和四个公开 ZIP 均已核对。 [主站下载页](https://gear.noginogi.sbs/downloads/) · [下载页提交](https://github.com/kidmaomao/gearscan/commit/9fec37763dbde17ada3ff00bfcec23f0b308ace1) · [站点检查](https://github.com/kidmaomao/gearscan/actions/runs/48586915275) · [Vercel 生产部署](https://vercel.com/kidmaomaos-projects/gearscan/HFwJizucWEuUVAsvTzdU667545YK)
- Netlify 生产部署 ID 为 `6b1acd1a8101c3c67b2d4bb8`。已核对公开页面与部署文件，三版安装包和语音附加包路径均以 HTTP 302 跳转到主站。 [Netlify 下载镜像](https://noginogi-downloads.netlify.app/downloads/) · [生产部署](https://app.netlify.com/projects/noginogi-downloads/deploys/6b1acd1a8101c3c67b2d4bb8)
- 蓝奏云目录 `Dilmeter_v1_6_10` 的提取码为 `cmik`。公开目录中的四个文件名和大小已核对，CN 包已从公开分享页实际下载并通过 SHA-256 校验。分享链接和提取码已写入两处下载页。 [蓝奏云公开目录](https://wwbnq.lanzouq.com/b01gijqg9c)

## 最终文件

| 文件 | 字节数 | SHA-256 | 蓝奏云和提取码 |
| --- | ---: | --- | --- |
| DilmeterCN.zip | 21119185 | `15c42a15c115f70eee2ff4c5e4c3555ec425e5425ad8a2e4d9ac2cf3319937f5` | [下载](https://wwbnq.lanzouq.com/iJcjM4j97kkf)（91cr） |
| DilmeterOT.zip | 21611979 | `0fae0368f893d993238b04be09c548a303775acc07dafd77596aa08344f623e1` | [下载](https://wwbnq.lanzouq.com/i2xcU4j97lgh)（d0wh） |
| DilmeterRT.zip | 21219400 | `67501cdc29b6769a0f925ca0ab63b997c83917f4896346fd263fac2d4e3f9cef` | [下载](https://wwbnq.lanzouq.com/irzCg4j97m8f)（a6xa） |
| Dilmeter-EdgeTTS-Addon-v1.0.0-win-x64.zip | 12704285 | `76ff5d87290ef55eab6b9e09098f7e02228da9b9c5c3cb605cf478e170243bb7` | [下载](https://wwbnq.lanzouq.com/iYI944j97msf)（7u77） |
