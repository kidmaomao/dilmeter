# DilmeterOT 1.6.11fix 发布记录

2026 年 12 月 16 日（香港时间）仅更新 OT。CN、RT 沿用 1.6.11，晓晓语音附加包沿用 1.0.0。与上次正式发布相比，只有 `DilmeterOT.zip` 和 `DilmeterOT.json` 发生变化。

## 本次公告

DilmeterOT v1.6.11fix 公告

- 修复台服普通米耶尔「神剑（射线）」漏报。多个碎片同时放射线时，只提醒一次。
- 本次仅更新 OT。CN 和 RT 保持 v1.6.11，无需更新。

## 修复与验证

- 台服普通米耶尔的射线起手使用 45056。旧版漏掉了这条消息。新版复用已有神剑技能校验，同一首领 250 毫秒内的碎片起手合并为一次。悔恨米耶尔的颜色判断保持原样。
- 12 月 15 日原始抓包的最后一帧不完整。此前 214,516 个完整网络帧中解析出 202,062 个游戏包，122 条有效碎片信号对应 31 轮起手。原版回放提醒 0 次，修复后 31 轮各产生一次 5 秒倒计时和一次提示音请求。此次验证为离线回放，未在游戏内实测。详见[台服回放说明](tw-support.md)。
- [三版构建和测试](https://github.com/kidmaomao/dilmeter/actions/runs/49794735788)通过。OT 另通过台服资源与术语、战斗记录、职业统计、首领提醒、更新兼容性和原始抓包回放测试。晓晓语音附加包联网测试读到 306 个音色并生成 22,896 字节的语音文件。
- OT 程序名为 `DilmeterOT-v1.6.11fix.exe`，Windows 文件版本为 `1.6.11.1`，产品版本为 `1.6.11fix`。旧客户端只比较三段数字，清单使用 `1.6.12-otfix.1`，显示版本为 `1.6.11fix`。已验证从 1.6.11 升级、安装后不重复提示和后续升级到正式版 1.6.12 的判断。

## 发布和下载

- [GitHub 正式版](https://github.com/kidmaomao/dilmeter/releases/tag/ot-v1.6.11fix)由[源码提交](https://github.com/kidmaomao/dilmeter/commit/1e5b87173810ad62cc25f9ca636673a20034a6f2)通过 [Release OT Hotfix](https://github.com/kidmaomao/dilmeter/actions/runs/49794738717) 构建。已下载八个正式文件，核对哈希、清单、公告、程序属性和 ZIP 内容，检查源码、构建日志和包内文件中的私有数据。另从 GitHub 的 latest 入口核验三份清单及 OT 安装包。
- [Gitee 正式版](https://gitee.com/kidmao100/dilmeter-releases/releases/tag/ot-v1.6.11fix)首次同步上传超时。通过 Edge 补传同一批三个 ZIP 后，[同步工作流](https://github.com/kidmaomao/dilmeter/actions/runs/49797329497)通过免登录下载、SHA-256 和公开清单检查。本机另行免登录下载三个包并与 GitHub 逐字节比对。仅更新 [OT 清单](https://gitee.com/kidmao100/dilmeter-releases/raw/master/latest/DilmeterOT.json)，[CN](https://gitee.com/kidmao100/dilmeter-releases/raw/master/latest/DilmeterCN.json) 和 [RT](https://gitee.com/kidmao100/dilmeter-releases/raw/master/latest/DilmeterRT.json) 清单与发布前一致。
- [蓝奏云目录](https://wwbnq.lanzouq.com/b01gik9f7i) `Dilmeter_v1_6_11fix` 的提取码为 `8j28`。从公开目录核对了四个文件名、大小及分享地址，独立文件提取码见下表。未从蓝奏云回下载。
- [主站下载页](https://gear.noginogi.sbs/downloads/)已核对分版显示、公告、全部清单和四个公开 ZIP 的大小及 SHA-256。[下载站提交](https://github.com/kidmaomao/gearscan/commit/c4f3fdceda35fcb03db995439632ad08ef642668) · [自动检查](https://github.com/kidmaomao/gearscan/actions/runs/49797840722) · [Vercel 生产部署](https://vercel.com/kidmaomaos-projects/gearscan/BAaC4TRipAak8NgBeTXWcNduEVuX)（部署记录 `8599724394`）
- [Netlify 镜像](https://noginogi-downloads.netlify.app/downloads/)的[生产部署](https://app.netlify.com/projects/noginogi-downloads/deploys/6b228608d7a5eaf8c77d28df)仅包含九个静态页面和配套文件。公开页面返回 HTTP 200，三版公告和各渠道链接已核实，四个 ZIP 路径均以 HTTP 302 跳转主站。

## 最终文件

| 文件 | 字节数 | SHA-256 | 蓝奏云和提取码 |
| --- | ---: | --- | --- |
| DilmeterCN.zip | 20989999 | `add415a8644bd1d48e746fad38b9bff80ef21b72746807a089f0905fb91582ec` | [下载](https://wwbnq.lanzouq.com/i7zME4jxnt7g)（ebfg） |
| DilmeterRT.zip | 21087404 | `2ec686fab4eadfc74e15aaced9117844ab701f43e0553557cb6844ae7a4b37f7` | [下载](https://wwbnq.lanzouq.com/iImWH4jxntyd)（a3o6） |
| DilmeterOT.zip | 21463027 | `d4c9390d54ea783c96fd7d055eec3ecefb8335bcd40f02d2570a297bca84ec0a` | [下载](https://wwbnq.lanzouq.com/icXj04jxnv2d)（cfb3） |
| Dilmeter-EdgeTTS-Addon-v1.0.0-win-x64.zip | 12704285 | `76ff5d87290ef55eab6b9e09098f7e02228da9b9c5c3cb605cf478e170243bb7` | [下载](https://wwbnq.lanzouq.com/i02Re4jxnvta)（c2v5） |
