<template>
    <section class="timeline-editor" :aria-label="t('时间轴提醒')">
        <header>
            <div class="heading"><v-icon icon="mdi-timeline-clock-outline" size="18" />{{ t("时间轴提醒") }}</div>
            <label><input type="checkbox" v-model="config.enabled" @change="changed" />{{ t("启用提醒") }}</label>
            <label><input type="checkbox" v-model="config.labels" @change="changed" />{{ t("显示技能名") }}</label>
            <label><input type="checkbox" v-model="config.showResult" @change="changed" />{{ t("击杀后结算") }}</label>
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
            <div class="coords">
                <label>X <input type="number" min="-32000" max="32000" v-model.number="config.x" @change="changed" /></label>
                <label>Y <input type="number" min="-32000" max="32000" v-model.number="config.y" @change="changed" /></label>
            </div>
        </div>
        <p>{{ t("键位可留空，仅作标记。实战按释放记录推进。解锁后可拖动，透明度和 DPI 跟随公共设置。") }}</p>
        <p>{{ t("后续技能沿所选方向排列。留招时，0 号位显示空置时长，补放后清除。备用牌冷却结束就会亮起。") }}</p>
        <div class="plan-title">
            <strong>{{ t("技能编排") }}</strong>
            <span>{{ config.plan.length }} / {{ TIMELINE_LIMIT }}</span>
            <div class="actions">
                <button type="button" class="load-example" :title="t('用默认示例替换当前编排，保存后生效')" @click="loadExample">{{ t("载入示例") }}</button>
                <button type="button" :disabled="!importable.length || full" @click="importSkills" :title="t('添加尚未编排的已启用技能，沿用已设冷却时间')">
                    <v-icon icon="mdi-import" size="15" />{{ t("从技能 CD 添加") }}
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
        <p>{{ t("链条绑定下一招，在组首输入轮次（1–99）。在优先级中选「备用」可将多张技能牌放在 0 号位下方。") }}</p>
        <div class="rows">
            <div class="row titles" aria-hidden="true">
                <span>{{ t("顺序") }}</span><span>{{ t("技能名") }}</span><span>{{ t("键位") }}</span>
                <span>{{ t("类型") }}</span><span>{{ t("CD 秒") }}</span><span>{{ t("优先级") }}</span>
                <span>{{ t("轮次") }}</span><span>{{ t("连招") }}</span>
            </div>
            <div v-for="(group, g) in groups" :key="group[0].id" class="group" :class="{ linked: group.length > 1 }">
                <div v-for="(s, i) in group" :key="s.id" class="entry">
                    <div class="row">
                        <div class="order" v-if="!i">
                            <button v-for="dir in [-1,1]" type="button" :key="dir" :disabled="!groups[g + dir]"
                                :title="t(dir === -1 ? '上移整组' : '下移整组')" :aria-label="s.name + t(dir === -1 ? '上移' : '下移')"
                                @click="move(s.id, dir)"><v-icon :icon="dir < 0 ? 'mdi-chevron-up' : 'mdi-chevron-down'" size="17" /></button>
                        </div>
                        <span v-else class="order"><v-icon icon="mdi-subdirectory-arrow-right" size="15" /></span>
                        <label class="name" :title="s.name + ' · ' + s.id">
                            <img :src="'/skill-icons/' + s.id + '.png'" alt="" @error="missing" />
                            <input type="text" :value="s.name" :aria-label="t('技能名') + ' ' + s.id" maxlength="12"
                                @change="s.name = value($event).trim() || s.name; changed()" />
                        </label>
                        <input class="key" type="text" placeholder="—" :title="t('键位可留空')" :value="s.key" :aria-label="s.name + t('键位')" maxlength="1" autocomplete="off"
                            @focus="selectText" @input="changeKey(s,$event)" />
                        <label class="kind"><span>{{ t("类型") }}</span>
                            <select :aria-label="s.name + t('类型')" v-model="s.type" @change="changed">
                                <option value="fixed">{{ t("固定 CD") }}</option>
                                <option value="variable">{{ t("变化 CD") }}</option>
                                <option value="buff">{{ t("续期 Buff") }}</option>
                            </select>
                        </label>
                        <label class="cd"><span>CD</span><input type="number" min="0" max="86400" step=".1" v-model.number="s.cd"
                            :aria-label="s.name + t('冷却秒数')" @change="changed" /></label>
                        <label v-if="s.type !== 'buff'" class="priority"><span>{{ t("优先级") }}</span>
                            <select :value="s.reserve ? 0 : s.priority" :aria-label="s.name + t('优先级')" @change="priority(s, $event)">
                                <option :value="1">{{ t("最高") }}</option><option :value="2">{{ t("优先") }}</option><option :value="3">{{ t("普通") }}</option>
                                <option :value="0">{{ t("备用") }}</option>
                            </select>
                        </label>
                        <span v-else class="priority role">Buff</span>
                        <label v-if="!i && primary(s)" class="repeat"><span>{{ t("轮次") }}</span>
                            <input v-model.number="s.repeat" type="number" inputmode="numeric" min="1" :max="TIMELINE_MAX_REPEAT" step="1"
                                :aria-label="s.name + t('轮次')" @focus="selectText" @change="changed" />
                        </label>
                        <span v-else class="repeat">—</span>
                        <button class="link" type="button" :aria-pressed="s.link" :disabled="!primary(s) || (i === group.length - 1 && !primary(groups[g + 1]?.[0]))"
                            :title="t(s.link ? '解除连招' : '绑定下一招')" :aria-label="s.name + t('绑定下一招')" @click="s.link = !s.link; changed()">
                            <v-icon :icon="s.link ? 'mdi-link-variant' : 'mdi-link-variant-off'" size="16" />
                        </button>
                        <button class="remove" type="button" :disabled="config.plan.length === 1" :title="t('移除技能')"
                            :aria-label="t('移除') + s.name" @click="remove(s.id)"><v-icon icon="mdi-close" size="16" /></button>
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
                    </div>
                </div>
            </div>
        </div>
        <p>{{ t("变化 CD 会根据实际减冷却和重置信号调整。Buff 单独显示，金色提示续期，招数表示预计覆盖的攻击数。") }}</p>
        <p v-if="config.showResult">{{ t("击杀后按主攻施放评分。留招、Buff 和备用技能不扣分。主攻就绪后停顿 4 秒会中断连击。") }}</p>
    </section>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from "vue";
import TimelineVisual from "./TimelineVisual.vue";
import EffectTimerSourcePicker from "./EffectTimerSourcePicker.vue";
import { builtinSkillCooldownRuleDescription, type SkillCooldownRule } from "@/skillCooldown";
import { TIMELINE_LIMIT, TIMELINE_MAX_REPEAT, defaultTimeline, moveTimelineGroup, normalizeTimeline, timelineGroups, timelineSample, timelineSkill,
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
const mainCount = computed(() => attacks.value.filter(primary).length);
const full = computed(() => props.config.plan.length >= TIMELINE_LIMIT);
const adding = ref(false);
const error = ref("");
const choices = computed(() => props.skills.filter(s => s.id > 0 && s.id <= 65535 && !props.config.plan.some(row => row.id === s.id)));
const importable = computed(() => Object.values(props.rules).filter(r => r.enabled && !r.barOnly &&
    r.skillId > 0 && r.skillId <= 65535 && !props.config.plan.some(s => s.id === r.skillId)));
const value = (e: Event) => (e.target as HTMLInputElement).value;
const clock = ref(Date.now());
const sampleAt = ref(clock.value);
const showingResult = ref(false);
const demo = ref<TimelineDemo>("normal");
const sample = computed(() => timelineSample(props.config, sampleAt.value, showingResult.value, demo.value));
let interval: number | undefined;
function stop() {
    window.clearInterval(interval);
    interval = undefined;
    showingResult.value = false;
    demo.value = "normal";
    clock.value = sampleAt.value = Date.now();
}
onBeforeUnmount(stop);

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
function priority(s: TimelineSkill, e: Event) {
    const level = Number(value(e));
    s.reserve = level === 0;
    if (level) s.priority = level;
    changed();
}
function source(s: TimelineSkill, e: Event) {
    s.ccId = value(e) === "condition" ?
        (props.conditions.find(c => c.id > 0 && c.name === s.name) ?? props.conditions.find(c => c.id > 0))?.id : undefined;
    changed();
}
function move(id: number, delta: number) {
    props.config.plan = moveTimelineGroup(props.config.plan, id, delta);
    changed();
}
function remove(id: number) {
    const plan = props.config.plan;
    const index = plan.findIndex(s => s.id === id);
    if (index < 0 || plan.length <= 1) return;
    if (plan[index - 1]?.link) plan[index - 1].link = plan[index].link;
    else if (plan[index].link && plan[index + 1]) plan[index + 1].repeat = plan[index].repeat;
    plan.splice(index, 1);
    changed();
}
function addSkill(s: Option) {
    if (full.value) return;
    if (!Number.isInteger(s.id) || s.id <= 0 || s.id > 65535) {error.value = "请输入有效的技能 ID"; return;}
    if (props.config.plan.some(row => row.id === s.id)) {error.value = "该技能已在编排中"; return;}
    const rule = props.rules[s.id];
    const variable = !!rule || !!builtinSkillCooldownRuleDescription(s.id);
    // Rank 1 Echoes of Salvation. Prefer the player's configured base CD.
    const cd = rule?.cooldownSeconds ?? (s.id === 59001 ? 5 : 0);
    props.config.plan.push(timelineSkill(s.id, s.name, "", cd, 3, variable ? "variable" : "fixed"));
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
@container (max-width: 660px) {
    .row.titles { display:none; }
    .row { grid-template-columns: 48px 1fr 1fr 1fr 1fr 36px 31px; gap: 7px 4px;
        grid-template-areas: "order name name name key link remove" "kind kind cd cd priority repeat repeat"; }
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
