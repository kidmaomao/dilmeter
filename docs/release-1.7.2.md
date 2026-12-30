# Dilmeter 1.7.2 发布记录

2026 年 12 月 30 日（香港时间）发布 CN、RT 和 OT。晓晓语音附加包沿用 1.0.0。

## 更新公告

```text
- 修复台服「戰場上的狂吼」生效及消失提示识别异常，导致加成提醒和统计遗漏的问题。
- 所有阿尔卡纳职业的 KPI 新增「战场的震慑」生效次数及持续时间统计。
- 优化演奏计次规则。只要有成员获得加成，即为演奏者计 1 次，即使本人未受益也会统计。多人受益及同一次演奏刷新不重复计次。
- 「查看记录」中的爆发峰值新增受益人数、命中次数及覆盖期间伤害，仅统计实际获得加成且在生效期间命中目标的成员。
```

## 构建与验证

- [源码提交](https://github.com/kidmaomao/dilmeter/commit/b87add12c65d5661d83174884b69148aab1a48dc)通过[持续集成检查](https://github.com/kidmaomao/dilmeter/actions/runs/52772870780)。三版的 Windows 文件版本与产品版本均为 `1.7.2.0`，更新清单的 `version` 和 `displayVersion` 均为 `1.7.2`。正式包中的公告与确认的四条原文一致。
- 三版 Go 测试、两套前端类型检查、20 项前端回归及三版晓晓语音附加包集成测试通过。回放验证了仅队友受益时的演奏计次、同次刷新去重、逐人峰值覆盖及单场导出再导入。
- 在临时目录模拟从 1.7.1 升级到 1.7.2，三版均通过下载、安装、配置保留、公告、重复更新判断和回滚检查。CN 使用 GitHub，OT 使用主站。RT 设为 Gitee 优先，本机访问原始清单链接时连接被重置，客户端自动切换到 GitHub 完成升级。

## 发布渠道

- [GitHub 正式版](https://github.com/kidmaomao/dilmeter/releases/tag/v1.7.2)已设为最新版。[发布工作流](https://github.com/kidmaomao/dilmeter/actions/runs/52772871968)完成 GitHub 发布后，Gitee 同步遇到域名解析故障。已免登录下载 GitHub 的四个 ZIP 及四份清单，核对文件名、文件大小、SHA-256、公告和包内文件。
- [Gitee 正式版](https://gitee.com/kidmao100/dilmeter-releases/releases/tag/v1.7.2)使用同一批 GitHub 主包。云端上传超时后从本机补传。首次复核时连接中断，[续传工作流](https://github.com/kidmaomao/dilmeter/actions/runs/52776233078)随后完成三个主包的免登录下载和 SHA-256 核验，写入并回读 [CN](https://gitee.com/kidmao100/dilmeter-releases/raw/master/latest/DilmeterCN.json)、[RT](https://gitee.com/kidmao100/dilmeter-releases/raw/master/latest/DilmeterRT.json)、[OT](https://gitee.com/kidmao100/dilmeter-releases/raw/master/latest/DilmeterOT.json) 的公开清单。本机也核对了三个免登录 ZIP 的 SHA-256 及公开仓库接口返回的三份清单。
- [蓝奏云版本目录](https://wwbnq.lanzouq.com/b01giqd3xc)的提取码为 `6u04`。已通过公开目录核对四个文件的名称、显示大小和分享地址。
- [主站下载页](https://gear.noginogi.sbs/downloads/)对应[下载站提交](https://github.com/kidmaomao/gearscan/commit/166b57c7868c724136168d9caecc4d0e41e4f4d7)和[生产部署](https://vercel.com/kidmaomaos-projects/gearscan/AgovCnyNVTZifJJ9tCjDHhHhShLT)。[下载页检查](https://github.com/kidmaomao/gearscan/actions/runs/52776834428)通过。公开页面、公告、四份清单、蓝奏云链接及提取码均已核对。四个公开 ZIP 与 GitHub 的大小和 SHA-256 一致。
- [Netlify 镜像](https://noginogi-downloads.netlify.app/downloads/)的[生产部署](https://app.netlify.com/projects/noginogi-downloads/deploys/6b351ea8716ee13d39c29acd)仅含九个页面、样式、脚本、图标及路由文件。已验证公开页面返回 HTTP 200，四个 ZIP 路径均以 HTTP 302 跳转至主站。

## 正式文件

| 文件 | 字节数 | SHA-256 | 蓝奏云和提取码 |
| --- | ---: | --- | --- |
| DilmeterCN.zip | 22725087 | `8da820c42417e4c1a8f017bcdc7813e9bd375efbfaa099c68cfe7b606e5f6e56` | [下载](https://wwbnq.lanzouq.com/iP4Ox4l9zkej)（fozk） |
| DilmeterRT.zip | 22819042 | `1b8dab0a983ca63f5e9be66722540ac6d67dd505deed78029b54a97227c6ce7e` | [下载](https://wwbnq.lanzouq.com/iAHQG4l9zkza)（6xap） |
| DilmeterOT.zip | 23195493 | `8d8b75c515ddfae98f31efce367127936eee8cc7a8f8cb6935fe670f7b1efe34` | [下载](https://wwbnq.lanzouq.com/iuCA14l9zlcd)（ebvq） |
| Dilmeter-EdgeTTS-Addon-v1.0.0-win-x64.zip | 12704285 | `76ff5d87290ef55eab6b9e09098f7e02228da9b9c5c3cb605cf478e170243bb7` | [下载](https://wwbnq.lanzouq.com/ia5jW4l9zlmd)（8qpu） |
