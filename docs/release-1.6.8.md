# Dilmeter 1.6.8 发布记录

本次新增 Boss 主动技能提醒、悔恨神剑黄蓝光提示、Edge TTS 音色与语速选择，以及数据管理。公告采用用户 2026-12-07 确认的四项文稿，见 [正式公告](release-notes-1.6.8.txt)。

## 源码与发布前验证

在已发布的 1.6.7 源码 `4720c68` 上整合本轮功能，保留二王走位辅助、队友浮窗与 DPI、BUFF 排序、即时浮层推送和 OT 繁体机制识别。通用 Boss 施放事件使用独立事件编号 28，避免与已发布的二王射线及地图事件冲突。

- CN、RT（`dilmeter_rt`）、OT 的完整 Go 测试与 Windows 构建通过。
- 两端前端类型检查、构建、Boss 提醒、方案、预览、原生推送、14 套配色、二王走位辅助、职业 KPI（含长枪）、战斗记录及工作流其余回归通过；OT 台服资源和术语检查通过。
- 三版本地发布包均完成独立数据目录启动，核对版本、文件属性、嵌入前端、三段提醒及黄蓝光第二段预览。ZIP 与清单 SHA-256、大小和包内公告一致，无抓包、日志或用户配置。
- 使用原 1.0.0 语音附加包完成三版集成检查；CN 在系统 Python 不可用时在线获取 311 个音色，并用云希、-20% 语速生成有效 MP3。音色数量以服务当前返回为准。

## 渠道同步

2026-12-07（香港时间）完成正式发布。各渠道使用同一批 GitHub 最终文件，没有混用本地候选包。

- 源码提交：[`57186df2773ed17b863337de464a90001a31db25`](https://github.com/kidmaomao/dilmeter/commit/57186df2773ed17b863337de464a90001a31db25)。[正式构建](https://github.com/kidmaomao/dilmeter/actions/runs/47680408176)完成 CN、RT、OT 和语音附加包的构建与 GitHub 发布；该轮仅 Gitee 附件上传因网络超时失败，随后单独续传成功。
- [GitHub Release](https://github.com/kidmaomao/dilmeter/releases/tag/v1.6.8) 与 [Gitee Release](https://gitee.com/kidmao100/dilmeter-releases/releases/tag/v1.6.8) 均已发布。Gitee 通过发行版编辑页补传三个最终包，再由[仅同步既有产物的工作流](https://github.com/kidmaomao/dilmeter/actions/runs/47683487869)完成免登录下载、哈希核对、正式版标记及更新清单发布。
- [下载页](https://gear.noginogi.sbs/downloads/)提交为 [`195a7ef003cbc4b9ad38c42f958e4af2b5d165ef`](https://github.com/kidmaomao/gearscan/commit/195a7ef003cbc4b9ad38c42f958e4af2b5d165ef)，[站点检查](https://github.com/kidmaomao/gearscan/actions/runs/47684321637)通过。[Vercel 生产部署](https://vercel.com/kidmaomaos-projects/gearscan/3GaicCrD2uvMzKoJ1fP8oXy87mDF)成功，GitHub deployment ID 为 `8330408555`。
- [Netlify 备用下载页](https://noginogi-downloads.netlify.app/downloads/)生产部署为 `6b15a743694ac8e8206185ee`，仅上传 9 个页面、样式、脚本、图标和路由文件。
- 蓝奏云目录为 `Dilmeter_v1_6_8`：[公开分享目录](https://wwbnq.lanzouq.com/b01gijawfi)，提取码 `7tpl`。已上传三个最终安装包及原 1.0.0 语音附加包，下载页同步了全部分享链接和提取码。

## 最终文件

| 文件 | 字节数 | SHA-256 | 蓝奏云和提取码 |
| --- | ---: | --- | --- |
| DilmeterCN.zip | 20955228 | `0ca5ad0c2549fd46a869425f9a11145399a38223892cbd7345d98411e48ce497` | [下载](https://wwbnq.lanzouq.com/iLUMP4irnqxc)（22kk） |
| DilmeterRT.zip | 21046671 | `a3a1eb3baaddc051358e0d29618873d39c5929c97cebda0bfdea437353367675` | [下载](https://wwbnq.lanzouq.com/iIfNR4irnshi)（14ze） |
| DilmeterOT.zip | 21425196 | `52b0dd75f07ce33d3a512502f50ebfc65ac471c29da364a07ce31c985c436157` | [下载](https://wwbnq.lanzouq.com/i6g454irnu1e)（bvop） |
| Dilmeter-EdgeTTS-Addon-v1.0.0-win-x64.zip | 12704285 | `76ff5d87290ef55eab6b9e09098f7e02228da9b9c5c3cb605cf478e170243bb7` | [下载](https://wwbnq.lanzouq.com/ihfVp4irnuxg)（97o9） |

## 发布后核验

- 三个最终 CI 安装包均实际启动，程序及产品版本为 `1.6.8.0`；在独立数据目录核对新版界面、三段提醒、黄蓝光及第二段预览。ZIP 内容、包内公告及更新清单的大小、SHA-256 一致。
- Gitee 免登录下载三个 ZIP 并核对 SHA-256 后才转为正式版。三份公开清单的版本、公告、大小、哈希和 Gitee 下载地址均通过复核：[CN 清单](https://gitee.com/kidmao100/dilmeter-releases/raw/master/latest/DilmeterCN.json?version=1.6.8)、[RT 清单](https://gitee.com/kidmao100/dilmeter-releases/raw/master/latest/DilmeterRT.json?version=1.6.8)、[OT 清单](https://gitee.com/kidmao100/dilmeter-releases/raw/master/latest/DilmeterOT.json?version=1.6.8)。
- 主站四个公开下载文件均与 GitHub 最终文件逐字节一致；站内三个更新清单指向本站 ZIP。页面显示完整的四项确认稿、新版本及所有备用入口，`npm run verify:dilmeter-downloads` 本地与 CI 均通过。
- Netlify 公开页面与上传的 1.6.8 页面完全一致；四个旧 ZIP 路径均以 302 跳转主站，不在 Netlify 托管二进制文件。
- 蓝奏云公开目录已核对四个文件名和大小，CN 独立链接的提取码已验证。用户随后明确要求“蓝奏云应该没问题了，不需要额外验证了”，因此停止额外验证；未完成蓝奏云实际下载文件的 SHA-256 校验，不将其记录为已通过。
- 语音附加包仍为 `1.0.0`，与此前版本逐字节相同，无需更换 addons 即可使用新增音色和语速设置。
