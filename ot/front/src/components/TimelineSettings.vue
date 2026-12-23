<template>
    <section class="timeline-editor" :aria-label="t('时间轴提醒')">
        <header>
            <div class="heading"><v-icon icon="mdi-timeline-clock-outline" size="18" />{{ t("时间轴提醒") }}</div>
            <label><input type="checkbox" v-model="config.enabled" @change="changed" />{{ t("启用提醒") }}</label>
            <label><input type="checkbox" v-model="config.showResult" @change="changed" />{{ t("击杀后结算") }}</label>
            <label><input type="checkbox" v-model="config.audio.enabled" @change="changed" />{{ t("时间轴音效") }}</label>
            <div class="actions">
                <button type="button" @click="preview(false)">{{ t("预览时间轴") }}</button>
                <button type="button" @click="preview(true)">{{ t("预览结算") }}</button>
                <button v-if="mainCount > 1" type="button" @click="preview(false, 'hold')">{{ t("预览留招") }}</button>
                <button v-if="reserves.length" type="button" @click="preview(false, 'reserve')">{{ t("预览备用") }}</button>
            </div>
        </header>
        <div class="sample" :class="{ result: showingResult }">
            <TimelineVisual :frame="sample" :now="clock" :style="{opacity: opacity / 100}" />
        </div>
        <div class="settings">
            <label>{{ t("可见技能") }}
                <select v-model.number="config.count" @change="changed">
                    <option v-for="n in [3,4,5,6,7,8]" :key="n" :value="n">{{ n }}</option>
                </select>
            </label>
            <label>{{ t("排列方向") }}
                <select v-model="config.direction" class="direction" @change="changed">
                    <option value="right">→ {{ t("向右") }}</option>
                    <option value="left">← {{ t("向左") }}</option>
                    <option value="down">↓ {{ t("向下") }}</option>
                    <option value="up">↑ {{ t("向上") }}</option>
                </select>
            </label>
            <label :title="t('长技能名会自动缩短，也可在下方「技能名」一栏填写简称。')">{{ t("技能名") }}
                <select class="name-mode" :value="!config.labels ? 'off' : config.queueLabels ? 'queue' : 'current'" @change="setNameMode">
                    <option value="current">{{ t("仅当前") }}</option>
                    <option value="queue">{{ t("当前和队列") }}</option>
                    <option value="off">{{ t("隐藏") }}</option>
                </select>
            </label>
            <span v-if="reserves.length" class="role">{{ t("备用技能") }} ×{{ reserves.length }}</span>
            <label v-if="buffs.length && mainCount">{{ t("Buff 覆盖") }}
                <select v-model="config.coverage" @change="changed">
                    <option value="auto">{{ t("最早到期") }}</option>
                    <option value="off">{{ t("关闭") }}</option>
                    <option v-for="row in buffs" :key="row.id" :value="String(row.id)">{{ row.name }}</option>
                </select>
            </label>
            <label v-if="buffs.length && mainCount && config.coverage !== 'off'">{{ t("施放间隔") }}
                <input type="number" min=".25" max="10" step=".25" v-model.number="config.beat" @change="changed" />{{ t("秒") }}
            </label>
            <label>{{ t("音量") }}<input class="volume" type="range" v-model.number="config.audio.volume" :disabled="!config.audio.enabled" min="0" max="100" step="5" @change="changed" />{{ config.audio.volume }}%</label>
            <label>{{ t("自动静音") }} CD ≤ <input type="number" min="0" max="86400" step=".1" v-model.number="config.audio.quietSeconds" @change="changed" />{{ t("秒") }}</label>
            <div class="coords">
                <label>X <input type="number" min="-32000" max="32000" v-model.number="config.x" @change="changed" /></label>
                <label>Y <input type="number" min="-32000" max="32000" v-model.number="config.y" @change="changed" /></label>
            </div>
        </div>
        <p>{{ t("键位可留空，仅作标记。实战按释放记录推进。解锁后可拖动，透明度和 DPI 跟随公共设置。") }}</p>
        <p>{{ t("跳过的技能会留在 0 号位。连按前一招时，已就绪的续招会让位。停手后若主攻仍需等待，优先级最高的可用留招会回到当前位。") }}</p>
        <p>{{ t("自动音效按 CD 判断是否静音。手动选择提示音或自定义语音可单独开启该项，选择「不提示」只保留动画。") }}</p>
        <div class="plan-title">
            <strong>{{ t("技能编排") }}</strong>
            <span>{{ config.plan.length }} / {{ TIMELINE_LIMIT }}</span>
            <div class="actions">
                <button type="button" class="load-example" :title="t('用默认示例替换当前编排，保存后生效')" @click="loadExample">{{ t("载入示例") }}</button>
                <button type="button" :disabled="!importable.length || full" @click="importSkills" :title="t('添加尚未编排的已启用技能，沿用已设冷却时间')">
                    <v-icon icon="mdi-import" size="15" />{{ t("从技能 CD 添加") }}
                </button>
                <button v-if="canChain" type="button" class="chain-all" :title="t('按当前顺序关联相邻主攻，备用和 Buff 分开保留')" @click="chainAll">
                    <v-icon icon="mdi-link-variant" size="15" />{{ t("串联主攻") }}
                </button>
                <button type="button" class="add" :disabled="full" @click="adding = !adding">
                    <v-icon :icon="adding ? 'mdi-close' : 'mdi-plus'" size="16" />{{ t(adding ? "取消" : "添加技能") }}
                </button>
            </div>
        </div>
        <div v-if="adding" class="picker">
            <span>{{ t("按技能名称或 ID 添加") }}</span>
            <EffectTimerSourcePicker source-type="skill" :source-id="0" :options="choices"
                :normalize-search="normalizeSearch" :translate="t" @select="addSkill" />
            <span v-if="error" role="alert">{{ t(error) }}</span>
        </div>
        <div v-if="ranked.length" class="ranking">
            <strong>{{ t("优先顺序") }}</strong>
            <div v-for="(s, i) in ranked" :key="s.id" class="rank" :class="{ target: over === i }"
                draggable="true" @dragstart="startRank(s.id, $event)" @dragend="endRank"
                @dragover.prevent="over = i" @dragleave.self="over = -1" @drop.prevent="reorder(dragged, i)">
                <span>{{ i + 1 }}</span><img :src="'/skill-icons/' + s.id + '.png'" draggable="false" alt="" @error="missing" />
                <b>{{ s.name }}</b>
                <button v-for="d in [-1,1]" :key="d" type="button" :disabled="!ranked[i+d]"
                    :aria-label="s.name + t(d < 0 ? '提高优先级' : '降低优先级')" @click="reorder(s.id,i+d)">
                    <v-icon :icon="d < 0 ? 'mdi-chevron-left' : 'mdi-chevron-right'" size="15" />
                </button>
            </div>
        </div>
        <p>{{ t("拖动技能或点箭头调整优先顺序，靠前的优先。连招按起手技排序，绑定后每招仍可单独设置 1–99 次。") }}</p>
        <div class="rows">
            <div class="row titles" aria-hidden="true">
                <span>{{ t("顺序") }}</span><span>{{ t("技能名") }}</span><span>{{ t("键位") }}</span>
                <span>{{ t("类型") }}</span><span>{{ t("CD 秒") }}</span><span>{{ t("用途") }}</span>
                <span>{{ t("轮次") }}</span><span>{{ t("连招") }}</span>
            </div>
            <div v-for="(group, g) in groups" :key="rowKey(group[0])" class="group" :class="{ linked: group.length > 1 }">
                <label v-if="group.length > 1" class="group-rounds">
                    <v-icon icon="mdi-link-variant" size="15" />{{ t("整组循环") }}
                    <input v-model.number="group[0].groupRepeat" type="number" min="1" :max="TIMELINE_MAX_REPEAT"
                        :aria-label="group[0].name + t('整组循环')" @focus="selectText" @change="changed" />
                    <span>{{ group.map(s => s.name + ' ×' + s.repeat).join(' → ') }}</span>
                </label>
                <div v-for="(s, i) in group" :key="rowKey(s)" class="entry" :data-row="rowNumber(s)">
                    <div class="row">
                        <div class="order" v-if="!i">
                            <button v-for="dir in [-1,1]" type="button" :key="dir" :disabled="!groups[g + dir]"
                                :title="t(dir === -1 ? '上移整组' : '下移整组')" :aria-label="s.name + t(dir === -1 ? '上移' : '下移')"
                                @click="move(s, dir)"><v-icon :icon="dir < 0 ? 'mdi-chevron-up' : 'mdi-chevron-down'" size="17" /></button>
                        </div>
                        <span v-else class="order"><v-icon icon="mdi-subdirectory-arrow-right" size="15" /></span>
                        <label class="name" :title="s.name + ' · ' + s.id">
                            <img :src="'/skill-icons/' + s.id + '.png'" alt="" @error="missing" />
                            <input type="text" :readonly="isCopy(s)" :value="s.name" :aria-label="t('技能名') + ' ' + s.id" maxlength="12"
                                @change="s.name = value($event).trim() || s.name; changed()" />
                        </label>
                        <input class="key" :readonly="isCopy(s)" type="text" placeholder="—" :title="t('键位可留空')" :value="s.key" :aria-label="s.name + t('键位')" maxlength="1" autocomplete="off"
                            @focus="selectText" @input="changeKey(s,$event)" />
                        <span v-if="primaryCharge(s)" class="kind role">{{ t(primaryCharge(s) === "charge" ? "纯充能" : "充能 + CD") }}</span>
                        <label v-else class="kind"><span>{{ t("类型") }}</span>
                            <select :disabled="isCopy(s)" :aria-label="s.name + t('类型')" v-model="s.type" @change="changed">
                                <option value="fixed">{{ t("固定 CD") }}</option>
                                <option value="variable">{{ t("变化 CD") }}</option>
                                <option value="buff" :disabled="reused(s)">{{ t("续期 Buff") }}</option>
                            </select>
                        </label>
                        <span v-if="primaryCharge(s) === 'charge'" class="cd role">{{ t("满充可用") }}</span>
                        <label v-else class="cd"><span>CD</span><input type="number" :min="primaryCharge(s) ? .1 : 0" max="86400" step=".1" :readonly="isCopy(s)" v-model.number="s.cd"
                            :aria-label="s.name + t('冷却秒数')" @change="changed" /></label>
                        <label v-if="s.type !== 'buff'" class="priority"><span>{{ t("用途") }}</span>
                            <select :disabled="reused(s)" :title="reused(s) ? t('重复编排的技能只能用于主攻') : undefined" :value="s.reserve ? 'reserve' : 'main'" :aria-label="s.name + t('用途')" @change="role(s, $event)">
                                <option value="main">{{ t("主攻") }}</option>
                                <option value="reserve">{{ t("备用") }}</option>
                            </select>
                        </label>
                        <span v-else class="priority role">Buff</span>
                        <label v-if="primary(s)" class="repeat"><span>{{ t("轮次") }}</span>
                            <input v-model.number="s.repeat" type="number" inputmode="numeric" min="1" :max="TIMELINE_MAX_REPEAT" step="1"
                                :aria-label="s.name + t('轮次')" @focus="selectText" @change="changed" />
                        </label>
                        <span v-else class="repeat">—</span>
                        <button class="link" type="button" :aria-pressed="s.link" :disabled="!primary(s) || (i === group.length - 1 && !primary(groups[g + 1]?.[0]))"
                            :title="t(s.link ? '解除连招' : '绑定下一招')" :aria-label="s.name + t('绑定下一招')" @click="s.link = !s.link; changed()">
                            <v-icon :icon="s.link ? 'mdi-link-variant' : 'mdi-link-variant-off'" size="16" />
                        </button>
                        <button class="remove" type="button" :disabled="config.plan.length === 1" :title="t('移除技能')"
                            :aria-label="t('移除') + s.name" @click="remove(s)"><v-icon icon="mdi-close" size="16" /></button>
                    </div>
                    <div v-if="isCopy(s)" class="skill-sounds reuse-hint">
                        {{ t("与第") }} {{ rowNumber(first(s)) }} {{ t("行共用键位、CD 和音效，轮次与连招可单独设置。") }}
                    </div>
                    <div v-else class="skill-sounds">
                        <TimelineSoundPicker v-for="cue in soundKeys(s)" :key="cue" :skill="s" :cue="cue"
                            :audio="config.audio" :translate="t" @change="changed" />
                        <button v-if="primary(s)" type="button" class="again" :disabled="full"
                            :aria-label="s.name + t('再加一次')" :title="t('把这招再次添加到编排末尾')" @click="addSkill(s)">
                            <v-icon icon="mdi-plus" size="14" />{{ t("再加一次") }}
                        </button>
                    </div>
                    <div v-if="s.type === 'buff'" class="buff-options">
                        <label>{{ t("持续时间来源") }}
                            <select class="duration-source" :value="s.ccId ? 'condition' : 'cast'" @change="source(s,$event)">
                                <option value="cast">{{ t("按技能施放") }}</option>
                                <option value="condition" :disabled="!conditions.length">{{ t("读取角色状态") }}</option>
                            </select>
                        </label>
                        <EffectTimerSourcePicker v-if="s.ccId" source-type="condition" :source-id="s.ccId" :options="conditions"
                            :normalize-search="normalizeSearch" :translate="t" @select="s.ccId=$event.id; changed()" />
                        <label v-else class="manual-duration">{{ t("持续") }} <input type="number" min=".1" max="86400" step=".1" v-model.number="s.duration" @change="changed" />{{ t("秒") }}</label>
                        <label>{{ t("提前续期") }} <input type="number" min="0" :max="s.ccId ? 86400 : s.duration - .1" step=".1" v-model.number="s.lead" @change="changed" />{{ t("秒") }}</label>
                        <label>{{ t("Buff 特效") }}
                            <select :aria-label="s.name+t('Buff 特效')" v-model="s.buffStyle" @change="s.buffColor=undefined; changed(); previewBuff(s.id)">
                                <option v-for="(name,k) in styleNames" :key="k" :value="k">{{ t(name) }}</option>
                            </select>
                        </label>
                        <label>{{ t("主题色") }}<input type="color" :value="s.buffColor || timelineBuffColors[s.buffStyle || 'plain']"
                            @change="s.buffColor=value($event); changed(); previewBuff(s.id)" /></label>
                        <button type="button" @click="previewBuff(s.id)">{{ t("预览续期") }}</button>
                    </div>
                </div>
            </div>
        </div>
        <p v-if="attacks.some(s => primaryCharge(s) === 'charge')">{{ t("牺牲之惩戒只看充能，达到 100% 后可用，无需等待冷却。") }}</p>
        <p v-if="attacks.some(s => primaryCharge(s) === 'hybrid')">{{ t("烬火引燃首次满充即可用，施放后需再次满充且冷却结束。图标下沿的蓝条表示充能进度。") }}</p>
        <p>{{ t("变化 CD 会根据实际减冷却和重置信号调整。Buff 单独显示，金色提示续期，招数表示预计覆盖的攻击数。") }}</p>
        <p v-if="config.showResult">{{ t("主攻每次施放都计分，顺序不限。主攻可用时连续停手 4 秒记一次中断。备用可续连击，Buff 不计分。主攻全在冷却或进入 Boss 机制时暂停计时。") }}</p>
    </section>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from "vue";
import TimelineVisual from "./TimelineVisual.vue";
import EffectTimerSourcePicker from "./EffectTimerSourcePicker.vue";
import { builtinSkillCooldownRuleDescription, type SkillCooldownRule } from "@/skillCooldown";
import TimelineSoundPicker from "./TimelineSoundPicker.vue";
import { timelineBuffColors, timelineChargeKind, type TimelineSoundKey } from "@/timelineReminder";
import { TIMELINE_LIMIT, TIMELINE_MAX_REPEAT, defaultTimeline, moveTimelineGroup, normalizeTimeline, rankTimelineSkill, timelinePriorities, timelineGroups, timelineSample, timelineSkill,
    type TimelineDemo, type TimelineFrame, type TimelineSettings, type TimelineSkill } from "@/timelineReminder";

interface Option { id: number; name: string }
const props = defineProps<{
    config: TimelineSettings; skills: Option[]; conditions: Option[];
    rules: Record<number, SkillCooldownRule>; opacity: number;
    normalizeSearch: (value: string) => string;
}>();
import { gameUiText as t } from "@/gameTerms";
const emit = defineEmits<{ change: [settings: TimelineSettings]; preview: [frame: TimelineFrame, duration: number, at: number] }>();
const groups = computed(() => timelineGroups(props.config.plan));
const buffs = computed(() => props.config.plan.filter(s => s.type === "buff"));
const attacks = computed(() => props.config.plan.filter(s => s.type !== "buff"));
const primary = (s?: TimelineSkill) => !!s && s.type !== "buff" && !s.reserve;
const reserves = computed(() => attacks.value.filter(s => s.reserve));
const ranked = computed(() => timelinePriorities(props.config.plan));
const mainCount = computed(() => attacks.value.length - reserves.value.length);
const first = (s:TimelineSkill) => props.config.plan.find(row => row.id === s.id)!;
const rowNumber = (s:TimelineSkill) => props.config.plan.indexOf(s) + 1;
const rowKey = (s:TimelineSkill) => s.id + "-" + rowNumber(s);
const isCopy = (s:TimelineSkill) => first(s) !== s;
const reused = (s:TimelineSkill) => props.config.plan.some(row=>row !== s && row.id===s.id);
const canChain = computed(() => props.config.plan.some((s,i,plan) => primary(s) && !s.link && primary(plan[i+1])) &&
    !props.config.plan.some(s => (s.groupRepeat ?? 1) > 1));
function chainAll() {
    props.config.plan.forEach((s,i,plan) => { if (primary(s) && primary(plan[i+1])) s.link=true; });
    changed();
}
const dragged = ref(0);
const over = ref(-1);
const full = computed(() => props.config.plan.length >= TIMELINE_LIMIT);
const adding = ref(false);
const error = ref("");
const styleNames = {plain:"简洁",song:"圣歌 · 音符",bow:"弓手 · 风羽",mage:"法师 · 法阵",armor:"战士 · 盾纹"};
function primaryCharge(s: TimelineSkill) {
    return s.type === "buff" ? undefined : timelineChargeKind(s.id);
}
function soundKeys(s:TimelineSkill):TimelineSoundKey[] {
    return s.type==="buff" ? ["warnSound","renewSound"] : (s.cd>0 || primaryCharge(s)) ? ["castSound","readySound"] : ["castSound"];
}
const choices = computed(() => props.skills.filter(s => s.id > 0 && s.id <= 65535 && !props.config.plan.some(row => row.id === s.id && !primary(row))));
const importable = computed(() => Object.values(props.rules).filter(r => r.enabled && !r.barOnly &&
    r.skillId > 0 && r.skillId <= 65535 && !props.config.plan.some(s => s.id === r.skillId)));
const value = (e: Event) => (e.target as HTMLInputElement).value;
const clock = ref(Date.now());
const sampleAt = ref(clock.value);
const showingResult = ref(false);
const demo = ref<TimelineDemo>("normal");
const buffDemo = ref(0);
const sample = computed(() => {
    const frame=timelineSample(props.config,sampleAt.value,showingResult.value,demo.value);
    if(buffDemo.value) {
        const b=frame.buffs?.find(s=>s.id===buffDemo.value);
        if(b) {
            const at=sampleAt.value+1650;
            b.endsAtMs=clock.value<at?at:at+30000;
            b.lead=2;
            if(clock.value>=at)b.renewedAtMs=at;
            frame.buffs=[b];frame.buff=b;
        }
    }
    return frame;
});
let interval: number | undefined;
function stop() {
    window.clearInterval(interval);
    interval = undefined;
    showingResult.value = false;
    buffDemo.value=0;
    demo.value = "normal";
    clock.value = sampleAt.value = Date.now();
}
onBeforeUnmount(stop);
function previewBuff(id:number){
    stop(); buffDemo.value=id;
    interval=window.setInterval(()=>{
        clock.value=Date.now();
        if(clock.value>=sampleAt.value+3400)stop();
    },60);
}

function changed() {
    stop();
    emit("change", normalizeTimeline(props.config));
}
function preview(result: boolean, mode: TimelineDemo = "normal") {
    stop();
    demo.value = mode;
    showingResult.value = result;
    const duration = result ? 3200 : 8000;
    emit("preview", sample.value, duration, sampleAt.value);
    interval = window.setInterval(() => {
        clock.value = Date.now();
        if (clock.value >= sampleAt.value + duration) stop();
    }, 80);
}
function missing(e: Event) {
    const img = e.target as HTMLImageElement;
    if (!img.src.endsWith("/10001.png")) img.src = "/skill-icons/10001.png";
}
function selectText(e: Event) {
    (e.target as HTMLInputElement).select();
}
function changeKey(s: TimelineSkill, e: Event) {
    const input = e.target as HTMLInputElement;
    const key = value(e).trim().toUpperCase();
    if (key && !/^[A-Z0-9]$/.test(key)) { input.value = s.key; input.select(); return; }
    const other = key && props.config.plan.find(row => row.key === key);
    if (other) other.key = s.key;
    input.value = s.key = key;
    changed();
}
function setNameMode(e: Event) {
    const mode = value(e);
    props.config.labels = mode !== "off";
    props.config.queueLabels = mode === "queue";
    changed();
}
function role(s: TimelineSkill, e: Event) {
    s.reserve = value(e) === "reserve";
    if (!s.reserve) s.priority = TIMELINE_LIMIT;
    changed();
}
function startRank(id: number, e: DragEvent) {
    dragged.value = id;
    if (e.dataTransfer) {
        e.dataTransfer.effectAllowed = "move";
        e.dataTransfer.setData("text/plain", String(id));
    }
}
function endRank() {
    dragged.value = 0;
    over.value = -1;
}
function reorder(id: number, index: number) {
    endRank();
    if (!id) return;
    rankTimelineSkill(props.config.plan, id, index);
    changed();
}
function source(s: TimelineSkill, e: Event) {
    s.ccId = value(e) === "condition" ?
        (props.conditions.find(c => c.id > 0 && c.name === s.name) ?? props.conditions.find(c => c.id > 0))?.id : undefined;
    changed();
}
function move(s: TimelineSkill, delta: number) {
    props.config.plan = moveTimelineGroup(props.config.plan, s, delta);
    changed();
}
function remove(s: TimelineSkill) {
    const plan = props.config.plan;
    const index = plan.indexOf(s);
    if (index < 0 || plan.length <= 1) return;
    if (plan[index - 1]?.link) plan[index - 1].link = plan[index].link;
    else if (plan[index].link && plan[index + 1]) plan[index + 1].groupRepeat = plan[index].groupRepeat;
    plan.splice(index, 1);
    changed();
}
function addSkill(s: Option) {
    if (full.value) return;
    if (!Number.isInteger(s.id) || s.id <= 0 || s.id > 65535) {error.value = "请输入有效的技能 ID"; return;}
    const existing = props.config.plan.find(row => row.id === s.id);
    if (existing) {
        if (!primary(existing)) {error.value = "备用和 Buff 只需添加一次"; return;}
        props.config.plan.push({ ...existing, repeat:1, groupRepeat:1, link:false });
        error.value = "";
        adding.value = false;
        changed();
        return;
    }
    const rule = props.rules[s.id];
    const variable = !!rule || !!builtinSkillCooldownRuleDescription(s.id);
    // Rank 1 Echoes of Salvation. Prefer the player's configured base CD.
    const cd = rule?.cooldownSeconds ?? (s.id === 59001 ? 5 : 0);
    props.config.plan.push(timelineSkill(s.id, s.name, "", cd, TIMELINE_LIMIT, variable ? "variable" : "fixed"));
    error.value = "";
    adding.value = false;
    changed();
}
function loadExample() {
    const example = defaultTimeline();
    props.config.plan = example.plan;
    props.config.coverage = example.coverage;
    adding.value = false;
    changed();
}
function importSkills() {
    for (const r of importable.value.slice(0, TIMELINE_LIMIT - props.config.plan.length)) {
        addSkill(props.skills.find(s => s.id === r.skillId) ?? { id:r.skillId, name: String(r.skillId) });
    }
}
</script>

<style scoped>
.timeline-editor {
    container-type: inline-size; min-width: 0; display: flex; flex-direction: column; gap: 10px;
    color: var(--ui-theme-text); font-size: 13px; padding: 14px 0;
}
header, .settings, .coords, .heading, .actions, label, .plan-title, .picker, button, .buff-options, .order {
    display: flex; gap: 7px; align-items: center; min-width: 0;
}
header, .settings, .plan-title, .buff-options, .picker { flex-wrap: wrap; gap: 10px 16px; }
.heading, .plan-title strong { font-size: 14px; font-weight: 600; }
.heading .v-icon { color:var(--ui-theme-accent-text); }
.actions, .coords { margin-left: auto; }
.actions { flex-wrap: wrap; }
.role { color:var(--ui-theme-accent-text); font-size:12px; }
.timeline-editor p, .plan-title > span, .titles, .order, .buff-options { color:var(--ui-theme-muted); }
.timeline-editor p { line-height: 1.65; margin: 0; }
.timeline-editor button, .timeline-editor input:not([type=checkbox]), .timeline-editor select {
    box-sizing: border-box; border: 1px solid var(--ui-theme-border); border-radius: 5px;
    height: 30px; padding: 0 7px; background: var(--ui-theme-control); color: var(--ui-theme-text); min-width:0;
}
.timeline-editor select { appearance: auto; }
.timeline-editor input[type=checkbox] { accent-color:var(--ui-color-accent); cursor:pointer; }
.timeline-editor button { justify-content:center; cursor:pointer; white-space: nowrap; }
.timeline-editor button:not(:disabled):hover, .timeline-editor .add, .timeline-editor .link[aria-pressed=true] {
    color:var(--ui-theme-accent-text); border-color:var(--ui-color-accent); background:var(--ui-theme-selection-soft);
}
.timeline-editor button:disabled { opacity:.35; cursor:default; }
.timeline-editor :is(input, select, button):focus-visible { outline: 2px solid var(--ui-color-accent); outline-offset:1px; }
.sample { background: #29313c; border: 1px solid var(--ui-theme-border); border-radius: 7px; overflow-x:auto;
    display:grid; align-items:center; justify-items:safe center; min-height:88px; padding: 6px 0; }
.timeline-editor label { white-space: nowrap; }
.settings select { max-width: 146px; }
.settings input, .buff-options input { width: 69px; }
.plan-title { margin-top: 6px; padding-top: 14px; border-top: 1px solid var(--ui-theme-border); gap:8px; }
.picker { padding: 8px; border-radius: 6px; background: var(--ui-theme-raised); }
.picker [role=alert] { color:var(--ui-theme-danger); }
.ranking, .rank { display:flex; align-items:center; gap:6px; }
.ranking { flex-wrap:wrap; }
.ranking strong, .group-rounds { font-size:12px; color:var(--ui-theme-muted); }
.rank { border:1px solid var(--ui-theme-border); border-radius:5px; padding:3px 4px 3px 7px;
    background:var(--ui-theme-control); cursor:grab; user-select:none; }
.rank.target { border-color:var(--ui-color-accent); }
.rank span { font-size:11px; color:var(--ui-theme-muted); font-variant-numeric:tabular-nums; }
.rank b { max-width:110px; white-space:nowrap; overflow:hidden; text-overflow:ellipsis; font-weight:500; }
.rank img { width:20px; height:20px; border-radius:3px; }
.timeline-editor .rank button { height:21px; width:18px; background:transparent; border-color:transparent; padding:0; }
.timeline-editor .rank button + button { margin-left:-5px; }
.group-rounds { padding:6px 10px 0 14px; }
.group-rounds span { overflow:hidden; text-overflow:ellipsis; color:var(--ui-theme-accent-text); }
.timeline-editor .group-rounds input[type=number] { width:52px; height:25px; flex-shrink:0; }
.rows { border: 1px solid var(--ui-theme-border); border-radius: 7px; overflow: hidden; }
.row { display:grid; align-items:center; grid-template-columns: 48px minmax(112px, 1fr) 40px 94px 72px 70px 57px 34px 28px;
    gap: 7px; padding: 7px 10px; text-align: center; }
.row.titles { background: var(--ui-theme-raised); font-size: 12px; }
.group, .entry + .entry { border-top: 1px solid var(--ui-theme-border); }
.linked { background: var(--ui-theme-selection-soft); box-shadow: inset 2px 0 var(--ui-color-accent); }
.row :is(input,select) { width:100%; }
.row .name img { width: 29px; height:29px; border-radius: 4px; }
.timeline-editor .row .name input:not(:focus) { background:transparent; border-color:transparent; padding:0; text-overflow:ellipsis; }
.row .key { text-align: center; font-weight: 600; }
.timeline-editor .row label input[type=number] { min-width:0; width:100%; }
.row label.repeat { position:relative; }
.row label.repeat::after { content:"×"; position:absolute; left:6px; color:var(--ui-theme-muted); pointer-events:none; }
.timeline-editor .row .repeat input[type=number] { padding:0 1px 0 17px; font-variant-numeric:tabular-nums; }
.order { justify-content:center; gap:0; }
.timeline-editor .row button { background:transparent; border: 1px solid transparent; color:var(--ui-theme-muted); height:26px; padding:0; }
.order button { width:24px; }
.timeline-editor .row .remove:not(:disabled):hover { color:var(--ui-theme-danger); }
.row label > span { display:none; }
.buff-options :deep(.effect-source-trigger) { width:172px; max-width:100%; height:30px; font-size:12px; border-radius:5px; }
.buff-options { margin: 0 10px 10px 66px; }
.settings .volume { width:88px; accent-color:var(--ui-color-accent); }
.skill-sounds { display:flex; flex-wrap:wrap; align-items:center; gap:6px 18px; margin:0 10px 9px 66px; }
.timeline-editor .again { height:26px; font-size:12px; margin-left:auto; color:var(--ui-theme-accent-text); }
.reuse-hint, .row input[readonly] { color:var(--ui-theme-muted); font-size:12px; }
.buff-options input[type=color] { width:42px; padding:2px; }
@container (max-width: 690px) {
    .row.titles { display:none; }
    .row { grid-template-columns: 48px 1fr 1fr 1fr 1fr 36px 31px; gap: 7px 4px;
        grid-template-areas: "order name name name key link remove" "kind kind cd cd priority repeat repeat"; }
    .skill-sounds { margin-left:10px; }
    .order { grid-area:order; } .name { grid-area:name; } .key { grid-area:key; }
    .link { grid-area:link; } .remove { grid-area:remove; }
    .kind { grid-area:kind; } .cd { grid-area:cd; } .priority { grid-area:priority; } .repeat { grid-area:repeat; }
    .row label.cd span { display:inline; }
    .buff-options { margin-left:10px; }
    .settings .coords { margin-left:0; }
}
@container (max-width: 435px) {
    .row { grid-template-columns: 48px 1fr 1fr 43px 29px 27px; grid-template-areas:
        "order name name key link remove" "kind kind cd cd cd cd" "priority priority priority repeat repeat repeat"; }
    .row label.priority span { display:inline; }
    .actions { margin-left:0; flex-wrap:wrap; }
}
</style>
