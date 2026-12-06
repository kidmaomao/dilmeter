# Boss 主动技能提醒候选清单（2026-11-30）

清单经用户确认后已接入现有“Boss 机制”页，操作顺序为“先选 Boss，再选择该 Boss 的技能”。Boss 选项按副本分组，必要时标明阶段或形态。实现与验证范围见 [主动技能提醒说明](boss-skill-reminders.md)。此表的候选覆盖范围不代表所有技能都已逐项验证起手信号。

## 数据来源与范围

- [Prilus 国服种族页](https://prilus.gitlab.io/zh-cn/race)、[技能页](https://prilus.gitlab.io/zh-cn/skill)。本次读取该站公开的 CN 资源，快照时间为 **2026-11-11T13:22:15+08:00**；它不是 11 月 30 日新生成的游戏数据。
- [资源文件](https://mabires3.pril.cc/resourcedata/cn/cn_resourcedata.bin.zst)；CreatedAt：`1794374535`；SHA-256：`b5daef89d97e716dceef18fd37dccc138da3f6547e6d3027fe8451fc82acd51c`。
- 当前国服范围：科隆巴斯简单（50% 尔格）、普通（100% 尔格）、深渊；格伦贝尔纳简单、普通、太古之冬；布里列赫普通各关、破碎的信仰。兼容对应练习模式的需求也纳入后续实现。
- 难度名称依据 [NEW RISE 改版公告](https://luoqi.tiancity.com/homepage/article/2025/12/09/66524.html)、[科隆巴斯深渊公告](https://luoqi.tiancity.com/homepage/article/2026/09/09/hxn64i.html)、[太古之冬及当前简单/普通名称](https://luoqi.tiancity.com/homepage/article/2026/08/12/hx5opn.html)、[破碎的信仰公告](https://luoqi.tiancity.com/homepage/article/2026/04/22/67020.html)。
- [2026 年 9 月机制调整公告](https://luoqi.tiancity.com/homepage/article/2026/09/09/hxn07f.html)用于交叉核对 Boss 范围和练习模式。
- `RaceList` 不提供完整的副本难度到种族编号映射；同一个编号可能被不同难度、练习模式使用。因此本表记录种族变体及技能等级，不把内部 normal/hard 名称直接等同于当前界面的难度。

## 筛选口径

- 已剔除明确被动：暴击、本能反映、格斗/魔法/元素/魔法武器精通、三类被动防御、魔法连接。移动施法和瞬间施法属于可启用技能，保留为通用主动候选。
- 保留专属攻击、主动切换、召唤及机制技能作为候选。多数专属技能在 Prilus 中的描述只有“临时”，且本次读取的 SkillList 不含可靠的统一主动/被动字段，不能仅据图标或技能编号完成全部语义判断。
- **候选清单不等于已经验证能提醒。** 后续应逐项区分“准备/起手可识别”“仅释放或伤害后可识别”“由召唤物执行”“暂无可用事件”；不能把命中事件表述为起手预警。
- 排除剧情、演出、友方、木头人、活动替身；佩隆 `193818 / NTD_Abyss_Folamh_Act` 的实际用途尚未验证，暂不并入本体白名单。
- 同一技能 ID 在不同 Boss 下独立配置，提醒来源至少同时匹配实体所属 Boss 与技能 ID；不因玩家使用同一通用技能而触发。

## 总览

| 副本 | Boss / 阶段 | 种族编号 | 候选数量 |
| --- | --- | --- | ---: |
| 科隆巴斯 | 伊鲁夏 | 193357, 193364 | 7 |
| 科隆巴斯 | 完全体格拉斯贝恩 | 193358 | 5 |
| 科隆巴斯 | 终极格拉斯贝恩（含深渊变体） | 193359, 193809 | 6 |
| 科隆巴斯 | 佩隆 | 193810 | 12 |
| 格伦贝尔纳 | 克罗克艾德 | 7520, 7576 | 5 |
| 格伦贝尔纳 | 凯莱赫·第一阶段 | 7517, 7575, 7584 | 7 |
| 格伦贝尔纳 | 凯莱赫·第二阶段 | 7518 | 6 |
| 格伦贝尔纳 | 不完整的空像（战斗实体） | 7586 | 6 |
| 格伦贝尔纳 | 冬季掠夺者 | 7587 | 8 |
| 布里列赫 | 枯木之佩塔克 | 7600, 7601 | 9 |
| 布里列赫 | 布隆塔纳斯 | 7602 | 13 |
| 布里列赫 | 雷内恩的米耶尔 | 7603 | 13 |
| 布里列赫 | 雷内恩的米耶尔：悔恨 | 7615 | 14 |

凯莱赫分为两个阶段行，因此总览的 13 行对应 12 个逻辑 Boss/形态选项；古代意志另记于下方，不提供空的主动技能列表。

## 科隆巴斯

### 伊鲁夏

保留两个副本种族记录；不能仅凭内部名称 normal 推断它对应现在的普通难度。30302 冰刃仍在种族表内，但国服 NEW RISE 公告明确说明已不再使用，因此从当前国服默认候选中排除。

种族：[193357](https://prilus.gitlab.io/zh-cn/race#q=193357) / `NTD_Irusan`；[193364](https://prilus.gitlab.io/zh-cn/race#q=193364) / `NTD_Irusan_normal`。

| 技能 ID | Prilus CN 技能名 |
| --- | --- |
| [20002](https://prilus.gitlab.io/zh-cn/skill#q=20002) | 重击 |
| [30102](https://prilus.gitlab.io/zh-cn/skill#q=30102) | 雷击 |
| [30202](https://prilus.gitlab.io/zh-cn/skill#q=30202) | 火球 |
| [30481](https://prilus.gitlab.io/zh-cn/skill#q=30481) | 瞬间施法 |
| [52149](https://prilus.gitlab.io/zh-cn/skill#q=52149) | 利爪 |
| [52150](https://prilus.gitlab.io/zh-cn/skill#q=52150) | 恶魔之光 |
| [52151](https://prilus.gitlab.io/zh-cn/skill#q=52151) | 黑暗诱惑 |

### 完全体格拉斯贝恩

与终极形态分别列出。52158 格拉斯贝恩混乱是自身进入易伤失能的机制状态，单列待验证，不作为主动攻击提醒默认项。

种族：[193358](https://prilus.gitlab.io/zh-cn/race#q=193358) / `NTD_GlasGhaibhleann`。

| 技能 ID | Prilus CN 技能名 |
| --- | --- |
| [52153](https://prilus.gitlab.io/zh-cn/skill#q=52153) | 连续爪击 |
| [52154](https://prilus.gitlab.io/zh-cn/skill#q=52154) | 剑刃飓风 |
| [52155](https://prilus.gitlab.io/zh-cn/skill#q=52155) | 尔格光波 |
| [52156](https://prilus.gitlab.io/zh-cn/skill#q=52156) | 尔格光波360度 |
| [52157](https://prilus.gitlab.io/zh-cn/skill#q=52157) | 尔格黑洞 |

### 终极格拉斯贝恩（含深渊变体）

普通副本与深渊实体分别为 193359、193809；主动候选技能编号集合相同。52158 另列为机制状态。

种族：[193359](https://prilus.gitlab.io/zh-cn/race#q=193359) / `NTD_GlasGhaibhleann_VeryHard`；[193809](https://prilus.gitlab.io/zh-cn/race#q=193809) / `NTD_Abyss_GlasGhaibhleann`。

| 技能 ID | Prilus CN 技能名 |
| --- | --- |
| [52152](https://prilus.gitlab.io/zh-cn/skill#q=52152) | 跳跃冲刺 |
| [52153](https://prilus.gitlab.io/zh-cn/skill#q=52153) | 连续爪击 |
| [52154](https://prilus.gitlab.io/zh-cn/skill#q=52154) | 剑刃飓风 |
| [52155](https://prilus.gitlab.io/zh-cn/skill#q=52155) | 尔格光波 |
| [52156](https://prilus.gitlab.io/zh-cn/skill#q=52156) | 尔格光波360度 |
| [52157](https://prilus.gitlab.io/zh-cn/skill#q=52157) | 尔格黑洞 |

### 佩隆

深渊 Boss。本体单独识别，三个幻影不自动当作本体。52422 的 Prilus CN 名称为尔格散射，国服深渊公告称尔格扩散，建议保留别名。

种族：[193810](https://prilus.gitlab.io/zh-cn/race#q=193810) / `NTD_Abyss_Folamh`。

| 技能 ID | Prilus CN 技能名 |
| --- | --- |
| [30201](https://prilus.gitlab.io/zh-cn/skill#q=30201) | 火箭 |
| [30202](https://prilus.gitlab.io/zh-cn/skill#q=30202) | 火球 |
| [30301](https://prilus.gitlab.io/zh-cn/skill#q=30301) | 冰箭 |
| [30480](https://prilus.gitlab.io/zh-cn/skill#q=30480) | 移动施法 |
| [30481](https://prilus.gitlab.io/zh-cn/skill#q=30481) | 瞬间施法 |
| [52418](https://prilus.gitlab.io/zh-cn/skill#q=52418) | 斗气波动 |
| [52419](https://prilus.gitlab.io/zh-cn/skill#q=52419) | 尔格龙卷风 |
| [52420](https://prilus.gitlab.io/zh-cn/skill#q=52420) | 尔格织网 |
| [52421](https://prilus.gitlab.io/zh-cn/skill#q=52421) | 尔格幽鬼爆发 |
| [52422](https://prilus.gitlab.io/zh-cn/skill#q=52422) | 尔格散射 |
| [52423](https://prilus.gitlab.io/zh-cn/skill#q=52423) | 尔格波动 |
| [52424](https://prilus.gitlab.io/zh-cn/skill#q=52424) | 尔格跃迁 |

## 格伦贝尔纳

### 克罗克艾德

包括基础与 hard 种族变体。技能集合相同，部分等级不同；hard 是资源内部名称，界面显示使用当前难度名称。

种族：[7520](https://prilus.gitlab.io/zh-cn/race#q=7520) / `CnocOighir`；[7576](https://prilus.gitlab.io/zh-cn/race#q=7576) / `CnocOighir_hard`。

| 技能 ID | Prilus CN 技能名 |
| --- | --- |
| [20002](https://prilus.gitlab.io/zh-cn/skill#q=20002) | 重击 |
| [22001](https://prilus.gitlab.io/zh-cn/skill#q=22001) | 风车 |
| [30302](https://prilus.gitlab.io/zh-cn/skill#q=30302) | 冰刃 |
| [30481](https://prilus.gitlab.io/zh-cn/skill#q=30481) | 瞬间施法 |
| [52185](https://prilus.gitlab.io/zh-cn/skill#q=52185) | 克罗克冰重击 |

### 凯莱赫·第一阶段

涵盖基础、hard、veryhard 种族变体；后两者技能等级不同于基础变体。

种族：[7517](https://prilus.gitlab.io/zh-cn/race#q=7517) / `Cailleach_Phase1`；[7575](https://prilus.gitlab.io/zh-cn/race#q=7575) / `Cailleach_Phase1_hard`；[7584](https://prilus.gitlab.io/zh-cn/race#q=7584) / `Cailleach_Phase1_veryhard`。

| 技能 ID | Prilus CN 技能名 |
| --- | --- |
| [30105](https://prilus.gitlab.io/zh-cn/skill#q=30105) | 雷霆万钧 |
| [52168](https://prilus.gitlab.io/zh-cn/skill#q=52168) | 凯莱赫冰火花 |
| [52169](https://prilus.gitlab.io/zh-cn/skill#q=52169) | 凯莱赫冰霜冲击 |
| [52170](https://prilus.gitlab.io/zh-cn/skill#q=52170) | 凯莱赫龟裂 |
| [52171](https://prilus.gitlab.io/zh-cn/skill#q=52171) | 凯莱赫焚烧大地 |
| [52172](https://prilus.gitlab.io/zh-cn/skill#q=52172) | 凯莱赫死亡降临 |
| [52173](https://prilus.gitlab.io/zh-cn/skill#q=52173) | 凯莱赫收集灵魂 |

### 凯莱赫·第二阶段

独立于第一阶段。不能把同名过场实体 7560、7561 加入战斗白名单。

种族：[7518](https://prilus.gitlab.io/zh-cn/race#q=7518) / `Cailleach_Phase2`。

| 技能 ID | Prilus CN 技能名 |
| --- | --- |
| [52177](https://prilus.gitlab.io/zh-cn/skill#q=52177) | 凯莱赫三连击 |
| [52178](https://prilus.gitlab.io/zh-cn/skill#q=52178) | 凯莱赫回旋斩 |
| [52179](https://prilus.gitlab.io/zh-cn/skill#q=52179) | 凯莱赫破冰箭 |
| [52180](https://prilus.gitlab.io/zh-cn/skill#q=52180) | 凯莱赫破坏光线 |
| [52182](https://prilus.gitlab.io/zh-cn/skill#q=52182) | 凯莱赫投掷连接 |
| [52184](https://prilus.gitlab.io/zh-cn/skill#q=52184) | 凯莱赫极寒之时 |

### 不完整的空像（战斗实体）

采用 Cailleach_Phase2_veryhard。7519、7554、7577、7585 等 Hidden/Dummy 记录只有三类被动防御，不作为主动施法来源。

种族：[7586](https://prilus.gitlab.io/zh-cn/race#q=7586) / `Cailleach_Phase2_veryhard`。

| 技能 ID | Prilus CN 技能名 |
| --- | --- |
| [52177](https://prilus.gitlab.io/zh-cn/skill#q=52177) | 凯莱赫三连击 |
| [52178](https://prilus.gitlab.io/zh-cn/skill#q=52178) | 凯莱赫回旋斩 |
| [52179](https://prilus.gitlab.io/zh-cn/skill#q=52179) | 凯莱赫破冰箭 |
| [52180](https://prilus.gitlab.io/zh-cn/skill#q=52180) | 凯莱赫破坏光线 |
| [52182](https://prilus.gitlab.io/zh-cn/skill#q=52182) | 凯莱赫投掷连接 |
| [52184](https://prilus.gitlab.io/zh-cn/skill#q=52184) | 凯莱赫极寒之时 |

### 冬季掠夺者

太古之冬形态。技能原始名称仍以凯莱赫开头，显示时可以保留原名，并由 Boss 分组说明实际使用者。

种族：[7587](https://prilus.gitlab.io/zh-cn/race#q=7587) / `Cailleach_Phase3_veryhard`。

| 技能 ID | Prilus CN 技能名 |
| --- | --- |
| [52177](https://prilus.gitlab.io/zh-cn/skill#q=52177) | 凯莱赫三连击 |
| [52178](https://prilus.gitlab.io/zh-cn/skill#q=52178) | 凯莱赫回旋斩 |
| [52179](https://prilus.gitlab.io/zh-cn/skill#q=52179) | 凯莱赫破冰箭 |
| [52180](https://prilus.gitlab.io/zh-cn/skill#q=52180) | 凯莱赫破坏光线 |
| [52182](https://prilus.gitlab.io/zh-cn/skill#q=52182) | 凯莱赫投掷连接 |
| [52184](https://prilus.gitlab.io/zh-cn/skill#q=52184) | 凯莱赫极寒之时 |
| [52186](https://prilus.gitlab.io/zh-cn/skill#q=52186) | 凯莱赫坠冰攻击 |
| [52187](https://prilus.gitlab.io/zh-cn/skill#q=52187) | 凯莱赫极寒的私语 |

## 布里列赫

### 枯木之佩塔克

合并显示两个战斗阶段，内部保留种族与技能等级对应关系。再会类切换动作也先保留为候选，是否提供提醒需验证实际技能事件。

种族：[7600](https://prilus.gitlab.io/zh-cn/race#q=7600) / `Vertrag_Dungeon_Phase1`；[7601](https://prilus.gitlab.io/zh-cn/race#q=7601) / `Vertrag_Dungeon_Phase2`。

| 技能 ID | Prilus CN 技能名 |
| --- | --- |
| [52300](https://prilus.gitlab.io/zh-cn/skill#q=52300) | 雪下的舞蹈 |
| [52301](https://prilus.gitlab.io/zh-cn/skill#q=52301) | 原野上吹拂的风 |
| [52302](https://prilus.gitlab.io/zh-cn/skill#q=52302) | 再会：格斗 |
| [52303](https://prilus.gitlab.io/zh-cn/skill#q=52303) | 风蚀 |
| [52304](https://prilus.gitlab.io/zh-cn/skill#q=52304) | 沉降 |
| [52305](https://prilus.gitlab.io/zh-cn/skill#q=52305) | 沉浸的视野 |
| [52306](https://prilus.gitlab.io/zh-cn/skill#q=52306) | 逐个击破 |
| [52307](https://prilus.gitlab.io/zh-cn/skill#q=52307) | 再会：近战战斗 |
| [52308](https://prilus.gitlab.io/zh-cn/skill#q=52308) | 连续指名 |

### 布隆塔纳斯

使用副本实体 Bronntanas；排除截图另一条 5225 / g27_Bronntanas_enemy 剧情实体。

种族：[7602](https://prilus.gitlab.io/zh-cn/race#q=7602) / `Bronntanas`。

| 技能 ID | Prilus CN 技能名 |
| --- | --- |
| [52350](https://prilus.gitlab.io/zh-cn/skill#q=52350) | 大地的呼唤 |
| [52351](https://prilus.gitlab.io/zh-cn/skill#q=52351) | 大地的回响 |
| [52352](https://prilus.gitlab.io/zh-cn/skill#q=52352) | 汹涌的冲撞(左侧) |
| [52353](https://prilus.gitlab.io/zh-cn/skill#q=52353) | 汹涌的冲撞(右侧) |
| [52354](https://prilus.gitlab.io/zh-cn/skill#q=52354) | 撕裂大地的愤怒(左侧) |
| [52355](https://prilus.gitlab.io/zh-cn/skill#q=52355) | 撕裂大地的愤怒(右侧) |
| [52356](https://prilus.gitlab.io/zh-cn/skill#q=52356) | 向大地倾吐的呼吸 |
| [52357](https://prilus.gitlab.io/zh-cn/skill#q=52357) | 向大地倾吐的强烈呼吸 |
| [52358](https://prilus.gitlab.io/zh-cn/skill#q=52358) | 风暴疾奔 |
| [52359](https://prilus.gitlab.io/zh-cn/skill#q=52359) | 跃空斩 |
| [52360](https://prilus.gitlab.io/zh-cn/skill#q=52360) | 愤怒奔袭 |
| [52361](https://prilus.gitlab.io/zh-cn/skill#q=52361) | 驭风奔袭 |
| [52362](https://prilus.gitlab.io/zh-cn/skill#q=52362) | 终末的漩涡 |

### 雷内恩的米耶尔

与悔恨版独立列出。技能、召唤与阶段机制只是静态候选，不能据此承诺都能提前提醒。

种族：[7603](https://prilus.gitlab.io/zh-cn/race#q=7603) / `Midir_Of_Leannan`。

| 技能 ID | Prilus CN 技能名 |
| --- | --- |
| [52401](https://prilus.gitlab.io/zh-cn/skill#q=52401) | 神剑 |
| [52402](https://prilus.gitlab.io/zh-cn/skill#q=52402) | 神枪 |
| [52403](https://prilus.gitlab.io/zh-cn/skill#q=52403) | 信念的风暴 |
| [52404](https://prilus.gitlab.io/zh-cn/skill#q=52404) | 神之降临 |
| [52405](https://prilus.gitlab.io/zh-cn/skill#q=52405) | 恩赐的后路 |
| [52406](https://prilus.gitlab.io/zh-cn/skill#q=52406) | 神的振翅 |
| [52407](https://prilus.gitlab.io/zh-cn/skill#q=52407) | 缠绕的神迹 |
| [52408](https://prilus.gitlab.io/zh-cn/skill#q=52408) | 召唤安乐碎片 |
| [52409](https://prilus.gitlab.io/zh-cn/skill#q=52409) | 博爱的连结 |
| [52410](https://prilus.gitlab.io/zh-cn/skill#q=52410) | 纯爱的屏障 |
| [52411](https://prilus.gitlab.io/zh-cn/skill#q=52411) | 偏爱的行迹 |
| [52412](https://prilus.gitlab.io/zh-cn/skill#q=52412) | 爱憎的审判 |
| [52413](https://prilus.gitlab.io/zh-cn/skill#q=52413) | 神罚 |

### 雷内恩的米耶尔：悔恨

破碎的信仰第四关实体。不能直接复用普通米耶尔的完整技能集合。

种族：[7615](https://prilus.gitlab.io/zh-cn/race#q=7615) / `Midir_Of_Leannan_Remorse`。

| 技能 ID | Prilus CN 技能名 |
| --- | --- |
| [52401](https://prilus.gitlab.io/zh-cn/skill#q=52401) | 神剑 |
| [52402](https://prilus.gitlab.io/zh-cn/skill#q=52402) | 神枪 |
| [52403](https://prilus.gitlab.io/zh-cn/skill#q=52403) | 信念的风暴 |
| [52404](https://prilus.gitlab.io/zh-cn/skill#q=52404) | 神之降临 |
| [52405](https://prilus.gitlab.io/zh-cn/skill#q=52405) | 恩赐的后路 |
| [52406](https://prilus.gitlab.io/zh-cn/skill#q=52406) | 神的振翅 |
| [52407](https://prilus.gitlab.io/zh-cn/skill#q=52407) | 缠绕的神迹 |
| [52408](https://prilus.gitlab.io/zh-cn/skill#q=52408) | 召唤安乐碎片 |
| [52409](https://prilus.gitlab.io/zh-cn/skill#q=52409) | 博爱的连结 |
| [52411](https://prilus.gitlab.io/zh-cn/skill#q=52411) | 偏爱的行迹 |
| [52414](https://prilus.gitlab.io/zh-cn/skill#q=52414) | 分裂的冲突 |
| [52415](https://prilus.gitlab.io/zh-cn/skill#q=52415) | 羽毛风暴 |
| [52416](https://prilus.gitlab.io/zh-cn/skill#q=52416) | 羽毛之舞 |
| [52417](https://prilus.gitlab.io/zh-cn/skill#q=52417) | 永恒的审判 |

## 相关实体和特殊项

| 实体 / 项目 | 种族 / 技能 | 处理建议 |
| --- | --- | --- |
| 古代意志 | 种族 7610 | 静态种族表仅列 23004、23005、23006 三项被动防御，无主动技能候选；其机制可继续留在 Boss 机制内。不能据此断言它在游戏中没有机制。 |
| 古代巨人 | 种族 7611–7614；风车 22001、风蚀 52303 | 佩塔克机制相关实体，作为“包含召唤物”扩展候选，不冒充佩塔克本体施法。 |
| 佩隆的幻影 | 种族 193811–193813 | 相比本体缺少 52424 尔格跃迁，其余 11 个非被动候选相同；需按召唤物归属和每次施法去重。 |
| 严冬的低语 | 种族 7588；追踪严冬的低语 52188 | 冬季掠夺者的机制实体，单独记录。 |
| 安乐碎片 | 种族 7604–7608、7616–7620、7622 | 静态技能表只列暴击；项目既有射线逻辑已处理部分碎片作为 52401 实际执行者。说明种族技能表不能替代实际施法来源校验；7622 是否也会执行射线待验证。 |
| 格拉斯贝恩混乱 | 技能 52158 | 描述是 Boss 自身失能、承受更多伤害的机制状态；暂不进入主动攻击选项，是否单独支持“破防/虚弱提示”另行决定。 |
| 伊鲁夏冰刃 | 技能 30302 | Prilus 种族表仍列出，但 2025-12-10 国服改版公告已说明不再使用；当前国服默认清单剔除，其他地区需要各自核对。 |
| 米耶尔技能编号与既有环绕球文案 | 神枪 52402、缠绕的神迹 52407 | Prilus 名称应按技能编号显示。现有环绕球规则是机制组合，其配置中的 52402 不应被误用为“缠绕的神迹”的技能名称映射；通用技能提醒与既有机制触发需分别处理。 |

## 实现衔接记录

- 现有设置：`cn-rt/front/src/bossMechanicAlert.ts`、`ot/front/src/bossMechanicAlert.ts`；现有 Boss 显示名：两端 `front/src/bossDisplay.ts`。
- 现有 `skill-action` 机制规则是具体机制实现，不代表已具备所有 Boss 的通用施法流。当前发布链包含本人与队友技能追踪，后续需要审查怪物施法、起手/释放、取消、重复打击及跨阶段清理。
- 先以本表作为选择器候选目录；未确认的起手时间、冷却、技能含义保持未知。技能等级 0 是资源中的有效配置，不能当作未拥有技能而删除。
- 新提醒与既有米耶尔射线、环绕球、佩隆龙卷风等专用机制可能重叠，实现时须避免同一事件重复提示。

## 本次核验

- 本表逐项从当前 CN RaceList.Skills 关联 SkillList、StringTable 生成；每个技能 ID 均存在，并校验所列种族确实包含该技能。
- 已核对被动排除列表、阶段/变体技能集合、普通与悔恨米耶尔的差集；保留原始技能等级供后续实现。
- 本次只生成清单文档及本地研究缓存，没有更改提醒功能、构建安装包或发布版本。
