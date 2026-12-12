# Dilmeter 1.6.11 发布记录

2026 年 12 月 12 日（香港时间），CN、RT、OT 正式发布。GitHub、Gitee 和蓝奏云的文件上传、核对完成后，再更新主站和 Netlify 下载页。

## 本次公告

Dilmeter v1.6.11 公告

- 修复佩隆尔格龙卷风和三王、四王神剑射线漏报。
- 恢复佩隆尔格「斗气波动」及四王「神之降临」「信念的风暴」「神的振翅」「分裂的冲突」的起手识别。佩塔克「逐个击破」增加短起手提醒，同一次施放只计时一次。
- 流星射手新增「水流箭·激流满层释放率」。消耗激流的水流箭中，七段攻击计为满层。获得流动的起始箭不计入分母，普通水流箭单独统计蓄满率。

## 构建与回归

- CN、RT（`dilmeter_rt`）和 OT 的 Go 测试通过。前端类型检查、构建、职业统计（含长枪）、战斗记录和 Boss 提醒回归通过。OT 另通过台服资源及术语检查。[构建代码检查](https://github.com/kidmaomao/dilmeter/actions/runs/48982926105) · [公告定稿后检查](https://github.com/kidmaomao/dilmeter/actions/runs/48984074971)
- 修复 Windows 初次生成设备文件时并发读取可能遇到的文件占用。三版设备码相关用例各重复 50 次通过。一次并行测试中的 RT 网络表用例在单独重跑及后续检查中通过。
- 12 月 11 日记录回放识别 37 次龙卷风、39 次黄线、13 次蓝线及 290 次其他机制起手。回放解析 1,670,055 个游戏包，另有两处读取错误。射线颜色的回放样本来自四王，未做游戏内实战验证。
- 流星射手样本中，获得流动的起始箭 303 次，均未纳入激流分母。消耗激流 253 次，其中七段 243 次。普通水流箭 303 次，其中蓄满 264 次。本版未纳入音波洗礼·爆音和重装炮火的新增统计。
- 三版 Windows 文件版本和产品版本均为 `1.6.11.0`。公告定稿后更新三个 ZIP 的 `release-notes.txt` 和外部清单，包内其余文件与原构建逐一比对一致。从 GitHub 重新取得最终八个文件，核对版本、内容、文件大小及 SHA-256，并完成私有数据检查。
- 语音附加包 1.0.0 与上版一致。联网集成测试读到 311 个音色，生成 22,896 字节的语音文件。

## 发布渠道

- [GitHub 正式版](https://github.com/kidmaomao/dilmeter/releases/tag/v1.6.11) 使用 [构建提交](https://github.com/kidmaomao/dilmeter/commit/54d89493d5099546b0e48d5aa79d07c40c3d8a45) 和 [定稿公告](https://github.com/kidmaomao/dilmeter/commit/7da2660b6c17123e46881cd50555a9475acfc38b)。[正式构建任务](https://github.com/kidmaomao/dilmeter/actions/runs/48982928457) 已完成 GitHub 发布，后续 Gitee 上传超时。
- [Gitee 正式版](https://gitee.com/kidmao100/dilmeter-releases/releases/tag/v1.6.11) 通过 Edge 续传同一批最终 ZIP。[同步工作流](https://github.com/kidmaomao/dilmeter/actions/runs/48984881337) 通过免登录下载、SHA-256 和公开清单校验。本地也通过公开仓库接口核对了三份清单并独立下载校验三个包。[CN 清单](https://gitee.com/kidmao100/dilmeter-releases/raw/master/latest/DilmeterCN.json) · [RT 清单](https://gitee.com/kidmao100/dilmeter-releases/raw/master/latest/DilmeterRT.json) · [OT 清单](https://gitee.com/kidmao100/dilmeter-releases/raw/master/latest/DilmeterOT.json)
- [蓝奏云目录](https://wwbnq.lanzouq.com/b01gijwh7c) `Dilmeter_v1_6_11_final` 的提取码为 `hivd`。已核对上传结果、公开目录、四个文件名、大小、分享链接和提取码。按本次更新的发布流程，蓝奏云无需回下载。两处下载页仅使用定稿文件的分享地址。
- [主站下载页](https://gear.noginogi.sbs/downloads/) 的生产部署记录为 `8496782491`。已检查公开公告、三个更新清单、附加包清单和四个 ZIP 的大小与 SHA-256。[下载站提交](https://github.com/kidmaomao/gearscan/commit/cf35a4245440d6f58b9b85bf285c56df2b2c4c5d) · [站点检查](https://github.com/kidmaomao/gearscan/actions/runs/48985314450) · [Vercel 生产部署](https://vercel.com/kidmaomaos-projects/gearscan/6BoMsJxQWUvgrQJYGHkhtYWTCP2a)
- [Netlify 下载镜像](https://noginogi-downloads.netlify.app/downloads/) 的[生产部署](https://app.netlify.com/projects/noginogi-downloads/deploys/6b1d5b5b20189c668d9632e0) 为 `6b1d5b5b20189c668d9632e0`。公开页面返回 HTTP 200，三个版本、公告和各渠道链接已核对。四个 ZIP 路径以 HTTP 302 跳转主站。部署中未包含安装包。

## 最终文件

| 文件 | 字节数 | SHA-256 | 蓝奏云和提取码 |
| --- | ---: | --- | --- |
| DilmeterCN.zip | 20989999 | `add415a8644bd1d48e746fad38b9bff80ef21b72746807a089f0905fb91582ec` | [下载](https://wwbnq.lanzouq.com/iMPuh4jgofih)（8bvn） |
| DilmeterRT.zip | 21087404 | `2ec686fab4eadfc74e15aaced9117844ab701f43e0553557cb6844ae7a4b37f7` | [下载](https://wwbnq.lanzouq.com/i5B2H4jgofyd)（3quw） |
| DilmeterOT.zip | 21462775 | `783575b753ea84f992690702051df4e78d7a90ee90680ad4421454ed3c056c26` | [下载](https://wwbnq.lanzouq.com/iOSgO4jgogdi)（bnzk） |
| Dilmeter-EdgeTTS-Addon-v1.0.0-win-x64.zip | 12704285 | `76ff5d87290ef55eab6b9e09098f7e02228da9b9c5c3cb605cf478e170243bb7` | [下载](https://wwbnq.lanzouq.com/iydPh4jgoglg)（3yqw） |
