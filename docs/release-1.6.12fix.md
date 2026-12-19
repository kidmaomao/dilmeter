# Dilmeter 1.6.12fix 发布记录

2026 年 12 月 19 日（香港时间）推送 CN、RT、OT 三版。晓晓语音附加包沿用 1.0.0。

## 本次公告

Dilmeter v1.6.12fix 公告
- 恢复托亚灵震爆的「提示进度」，可设置 1%～100%，默认 95%。达到设定比例后可持续显示至消耗，或仅闪一次。充满后才刷新其他技能冷却。
- 如果 v1.6.12 已将原来的比例保存为 100%，请在「提醒设置 → 技能 CD 提醒 → 托亚灵震爆」中重新设置。

## 修复与升级验证

- [发布提交](https://github.com/kidmaomao/dilmeter/commit/9213a5672341b2aa206e9522eb2ca4aa602abc14)通过[持续集成检查](https://github.com/kidmaomao/dilmeter/actions/runs/50443243284)。三份 Windows 程序的文件版本为 `1.6.12.1`，产品版本为 `1.6.12fix`。正式包已核对文件名、包内文件、公告、更新清单、字节数和 SHA-256。
- 三版 Go 测试、两套前端类型检查、技能提醒、预览、战斗分析、台服资源和术语检查均通过。用 Vue 渲染两套提醒设置，确认 73% 与「仅闪一次」可以同时选中。模拟能量上升、消耗和再次充能，覆盖 1%、73%、95%、100%，验证首次达标后充满不会重复提醒，其他技能只在满能量时刷新。烬火引燃仍需满能量且冷却完成。
- 三版清单均以 `1.6.13-fix.1` 比较更新，`displayVersion` 为 `1.6.12fix`。旧 CN、RT 的更新提示会显示内部版本号。用 v1.6.12 的三版更新代码和原正式包，从 GitHub 读取线上清单、下载、核对 SHA-256、解压并在临时目录替换程序，确认测试配置未被覆盖、公告已更新。修复版不会重复更新或回退，后续 1.6.13 正式版可继续升级。OT 另从主站成功完成相同的升级测试。未替换用户正在使用的程序。
- OT 使用 Gitee 优先时，本机网络访问公开清单的重定向地址出现连接重置，自动回退到 GitHub 并通过安装测试。Gitee 云端确认三份公开清单可读取，本地也通过公开仓库接口核对了清单。

## 分发渠道

- [GitHub 正式版](https://github.com/kidmaomao/dilmeter/releases/tag/v1.6.12fix)由[发布工作流](https://github.com/kidmaomao/dilmeter/actions/runs/50443243442)构建。确认已设为最新版，八个正式资源均可公开下载。
- [Gitee 正式版](https://gitee.com/kidmao100/dilmeter-releases/releases/tag/v1.6.12fix)初次云端上传超时。通过网页补传相同的三个 ZIP，再由[续传工作流](https://github.com/kidmaomao/dilmeter/actions/runs/50444386841)核验哈希并发布清单。本地另行免登录下载三个附件，SHA-256 均与 GitHub 一致。公开清单为 [CN](https://gitee.com/kidmao100/dilmeter-releases/raw/master/latest/DilmeterCN.json)、[RT](https://gitee.com/kidmao100/dilmeter-releases/raw/master/latest/DilmeterRT.json)、[OT](https://gitee.com/kidmao100/dilmeter-releases/raw/master/latest/DilmeterOT.json)。
- [蓝奏云公开目录](https://wwbnq.lanzouq.com/b01gikhbid)，提取码 `btyb`。已在分享页输入提取码并核对四个文件的名称、链接和显示大小。
- [主站下载页](https://gear.noginogi.sbs/downloads/)对应[下载站提交](https://github.com/kidmaomao/gearscan/commit/c4598bc374bbe81f0ac881f3a697696cfb2264db)和[生产部署](https://vercel.com/kidmaomaos-projects/gearscan/2cwX5PdrySBEfy5nQAbpkQ1AhfAs)。[下载页检查](https://github.com/kidmaomao/gearscan/actions/runs/50444636786)通过。首次下载出现中断，重试后核对公告、公开下载、四份清单和 ZIP 哈希，测试修复版与下一正式版切换时隐藏旧版下载入口。
- [Netlify 镜像](https://noginogi-downloads.netlify.app/downloads/)的[生产部署](https://app.netlify.com/projects/noginogi-downloads/deploys/6b260b8b7bfe3dd935ba18de)只包含九个页面、资源及路由文件。核实公开页面及四个 ZIP 路径到主站的 HTTP 302 跳转。

## 正式文件

| 文件 | 字节数 | SHA-256 | 蓝奏云和提取码 |
| --- | ---: | --- | --- |
| DilmeterCN.zip | 21017953 | `5e6c3e755f5ea02ed878bcd4104fa3e54a6a77e1c07c1e9e4a984605176727b7` | [下载](https://wwbnq.lanzouq.com/iOaKw4k7zbbe)（8ykm） |
| DilmeterRT.zip | 21114253 | `15fd5b92e9c45e0585f9564b1dab2682f65db7b48523f46e2b66418eaeb688fe` | [下载](https://wwbnq.lanzouq.com/ig1B64k7zble)（85as） |
| DilmeterOT.zip | 21490637 | `34f106ae6d9a8e73cec5058b4907a44568e35f81e763399425083a8cfa2d549e` | [下载](https://wwbnq.lanzouq.com/izZcD4k7zbqj)（gq7a） |
| Dilmeter-EdgeTTS-Addon-v1.0.0-win-x64.zip | 12704285 | `76ff5d87290ef55eab6b9e09098f7e02228da9b9c5c3cb605cf478e170243bb7` | [下载](https://wwbnq.lanzouq.com/i0gmb4k7zbra)（8p3m） |
