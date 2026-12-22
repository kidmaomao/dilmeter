<template>
    <div class="timeline-visual">
        <div v-if="finished && frame.result" class="clear-card" role="status">
            <strong class="grade">{{ grade.grade }}</strong>
            <div class="summary">
                <div class="title">{{ t("Boss 已击杀") }}</div>
                <div class="metrics">{{ t("完成度") }} <b>{{ grade.percent }}</b>
                    <span>{{ t("最高连击") }} <b>{{ frame.result.peak }}</b></span>
                </div>
            </div>
        </div>
        <section v-else class="rail" :class="[direction, { vertical, 'no-labels': !frame.labels }]"
            :style="{ width: box.width + 'px' }" :aria-label="t('时间轴提醒')">
            <div v-if="buffs.length" class="buff-row">
                <div v-for="b in shownBuffs" :key="b.id" class="mini buff" :class="{ ending: b.ending, inactive: b.cooling }">
                    <img :src="icon(b.id)" alt="" @error="missing" />
                    <span class="mini-name" v-if="frame.labels">{{ b.name }}</span>
                    <b v-else-if="b.key">{{ b.key }}</b>
                    <span>{{ b.text }}</span>
                    <span v-if="b.id === frame.buff?.id && forecast.covered && !b.ending" class="coverage">{{ forecast.covered }}{{ t("招") }}</span>
                </div>
                <span v-if="buffs.length > shownBuffs.length" class="overflow">+{{ buffs.length - shownBuffs.length }}</span>
            </div>
            <div v-if="laneLength" class="lane" :class="{ stacked: cards.length > 1 || fan.held > 0, 'with-held': fan.held > 0 }" :style="vertical ? { height: laneLength + 8 + 'px' } : undefined">
                <div v-for="card in cards" :key="card.id" class="pocket optional" :class="{ ready: !card.timer }"
                    :style="cardPosition(card.slot)" :aria-label="[t('备用'), card.name, card.title].join(' ')">
                    <strong class="caption">{{ card.title }}</strong>
                    <span class="picture">
                        <span class="face">
                            <img :src="icon(card.id)" alt="" draggable="false" @error="missing" />
                            <span class="rim"></span>
                        </span>
                        <b v-if="card.timer" class="veil">{{ card.timer }}</b>
                        <kbd v-if="card.key">{{ card.key }}</kbd>
                    </span>
                    <span v-if="frame.labels" class="skill-label" :class="{ long: !vertical && card.name.length >= 4 }">{{ card.name }}</span>
                </div>
                <div v-for="g in groups" :key="g.id" class="phrase" :style="position(g.i, g.len)"></div>
                <div v-for="s in notes" :key="s.id" class="note"
                    :class="{ current: s.index === 0, held: s.index < 0, cooling: s.timer }"
                    :style="{ ...position(s.index), zIndex: s.idle ? cards.length + 1 : undefined }" :aria-current="s.index === 0 ? 'step' : undefined"
                    :aria-label="[s.index < 0 ? t('0 号位') : '', s.name, s.key, s.timer, s.idle].filter(Boolean).join(' ')">
                    <i v-if="s.index > 0 && slots[s.index - 1].group !== slots[s.index].group"
                        class="mdi" :class="'mdi-chevron-' + direction" aria-hidden="true"></i>
                    <strong v-if="s.idle" class="caption">{{ s.idle }}</strong>
                    <strong v-else-if="!s.index" class="caption">{{ t(caption) }}</strong>
                    <span v-if="s.round" class="round">{{ s.round }}</span>
                    <span class="picture">
                        <img :src="icon(s.id)" alt="" draggable="false" @error="missing" />
                        <span v-if="s.idle" class="rim"></span>
                        <b v-if="s.timer" class="veil" :style="{ '--remaining': s.fraction + 'turn' }">{{ s.timer }}</b>
                        <kbd v-if="s.key">{{ s.key }}</kbd>
                    </span>
                    <span v-if="frame.labels" class="skill-label" :class="{ long: !vertical && s.name.length > 4 }">{{ s.name }}</span>
                </div>
            </div>
        </section>
    </div>
</template>

<script setup lang="ts">
import { computed } from "vue";
import { timelineFan, timelineForecast, timelineGrade, timelineSize, type TimelineFrame } from "@/timelineReminder";
import { gameUiText as t } from "@/gameTerms";
const props = defineProps<{ frame: TimelineFrame; now: number }>();
const icon = (id: number) => "/skill-icons/" + id + ".png";
function missing(e: Event) {
    const img = e.target as HTMLImageElement;
    if (!img.src.endsWith("/10001.png")) img.src = icon(10001);
}
const seconds = (n: number) => (n < 10 ? Math.max(.1, n).toFixed(1) : Math.ceil(n)) + "s";
const finished = computed(() => (props.frame.result?.endsAtMs || 0) > props.now);
const grade = computed(() => timelineGrade(props.frame.result?.hits || 0, props.frame.result?.total || 0));
const box = computed(() => timelineSize(props.frame, props.now));
const forecast = computed(() => timelineForecast(props.frame, props.now));
const direction = computed(() => props.frame.direction ?? "right");
const fan = computed(() => timelineFan(props.frame));
const vertical = computed(() => fan.value.vertical);
function position(i: number, groupSize = 0, offset = 0) {
    const start = { right: "left", left: "right", up: "bottom", down: "top" }[direction.value];
    const { pitch, span } = fan.value;
    const inset = groupSize ? 2 : 0;
    return {
        [start]: span + i * pitch + offset + (vertical.value ? 4 : 6) + inset + "px",
        [vertical.value ? "height" : "width"]: (groupSize || 1) * pitch - 2 * inset + "px",
    };
}
function cardPosition(slot: number) {
    const { stride, held, reserves } = fan.value;
    const sign = direction.value === "left" || direction.value === "up" ? 1 : -1;
    const tilt = Math.min(32, 22 + slot * 4) * sign;
    const offset = (slot + Number(held > 0)) * stride;
    return { ...position(-Math.max(held, 1), 0, -offset), zIndex: reserves - slot, "--angle": tilt + "deg" };
}
const buffs = computed(() => (props.frame.buffs ?? []).map(b => {
    const left = (b.endsAtMs - props.now) / 1000;
    const cd = (b.readyAtMs - props.now) / 1000;
    const cooling = !b.untimed && left <= 0 && cd > 0;
    const ending = !b.untimed && !cooling && left <= b.lead;
    const text = b.untimed ? t("生效中") : left > 0 ? seconds(left) : cooling ? "CD " + seconds(cd) : t("待补");
    return { ...b, text, ending, cooling, order: b.untimed ? Infinity : cooling ? b.readyAtMs : Math.max(props.now, b.endsAtMs) };
}));
const shownBuffs = computed(() => {
    const list = buffs.value;
    const minWidth = props.frame.labels ? 112 : 78;
    if (list.length * minWidth <= box.value.width - 8) return list;
    const count = Math.max(1, Math.floor((box.value.width - 34) / minWidth));
    return [...list].sort((a,b) => Number(b.ending) - Number(a.ending) || a.order - b.order).slice(0, count);
});
const laneLength = computed(() => props.frame.slots.length * fan.value.pitch + fan.value.span);
const cards = computed(() => (props.frame.reserves ?? []).map((s, slot, all) => {
    const cd = (s.readyAtMs - props.now) / 1000;
    const title = all.length === 1 && !fan.value.held ? (cd > 0 ? t("备用") : t("备用就绪")) :
        slot === all.length - 1 ? t("备用") + (all.length > 1 ? " ×" + all.length : "") : "";
    return { ...s, slot, timer: cd > 0 ? seconds(cd) : "", title };
}));
const slots = computed(() => props.frame.slots.map((s,i) => {
    const left = (Math.max(s.readyAtMs, i === 0 ? s.groupReadyMs : 0) - props.now) / 1000;
    const energy = s.energy == null || s.energy >= 100 ? "" : s.energy < 0 ? t("蓄能") : s.energy + "%";
    const first = props.frame.slots[i - 1]?.group !== s.group;
    const round = first && s.repeat > 1 ? (s.pass > 1 || (!i && props.frame.locked) ? s.pass + "/" + s.repeat : "×" + s.repeat) : "";
    return { ...s, index: i, idle: "", round, timer: left > 0 ? seconds(left) : energy,
        fraction: Math.min(1, Math.max(0, left / Math.max(.1, s.cd))) };
}));
// Negative indices run in plan order up to the current attack. Each idle
// clock stays with its own skill, including when a different one is used.
const notes = computed(() => {
    const held = (props.frame.held ?? []).map((s,i,all) => {
        const elapsed = Math.max(0, props.now - s.sinceMs) / 1000;
        const age = elapsed < 100 ? elapsed.toFixed(1) : Math.floor(elapsed);
        return { ...s, index: i - all.length, idle: t("空置") + " " + age + "s", timer: "", fraction: 0, round: "" };
    });
    return [...held, ...slots.value];
});
const caption = computed(() => {
    if ((props.frame.feedbackUntil ?? 0) > props.now) {
        if (props.frame.feedback === "gap") return "节奏中断";
        if (props.frame.feedback === "wrong") return "继续连招";
    }
    if (slots.value[0]?.energy != null && slots.value[0].energy < 100 && slots.value[0].readyAtMs <= props.now) return "等待能量";
    return slots.value[0]?.timer ? "等待冷却" : props.frame.locked ? "继续连招" : "当前";
});
const groups = computed(() => slots.value.flatMap((s,i,all) => {
    if (all[i-1]?.group === s.group) return [];
    const len = all.filter(row => row.group === s.group).length;
    return len === 1 && !s.link && s.repeat === 1 && s.id === s.group ? [] :
        [{ id: s.group, len, i }];
}));
</script>

<style scoped>
.timeline-visual {
    --warm: #ecd29f; --focus: #ffda87; --mint: #a4dcca; --line: #b4afcc;
    color: #f4f5f7; font: 500 13px/1.35 "Microsoft YaHei UI","Microsoft YaHei",sans-serif;
    font-variant-numeric: tabular-nums; pointer-events: none; user-select: none; text-align: left;
}
.timeline-visual * { box-sizing: border-box; }
.buff-row { display:flex; padding:0 4px; align-items:center; }
.buff-row { height:22px; gap:6px; }
.left .buff-row { justify-content:flex-end; }
.caption, .mini, .overflow, .skill-label, .veil, .note .mdi {
    text-shadow: 0 1px 2px #05080e, 0 0 3px #05080e;
    -webkit-text-stroke: 2px rgba(12,16,22,.85); paint-order:stroke fill;
}
.mini { display:flex; align-items:center; gap:4px; min-width:0; height:22px;
    font-size:11px; line-height:18px; white-space:nowrap; font-weight:600; }
.mini img { width:16px; height:16px; border-radius:3px; box-shadow:0 0 0 1px #131822; }
.mini-name { min-width:0; overflow:hidden; text-overflow:ellipsis; }
.mini b { font:600 12px/1 "Segoe UI",sans-serif; }
.buff { color:var(--mint); flex:0 1 auto; }
.buff .mini-name { max-width:72px; }
.buff .coverage { color:#d4e7e3; }
.inactive, .overflow { color:#c1cbd3; }
.ending { color:var(--warm); }
.lane { height:82px; position:relative; }
.no-labels .lane { height:64px; }
.note, .phrase, .pocket { position:absolute; transition:left .16s ease, right .16s ease, top .16s ease, bottom .16s ease; }
.note, .pocket { top:0; height:100%; }
.caption, .skill-label { position:absolute; left:0; width:100%; text-align:center; font-weight:600;
    line-height:17px; white-space:nowrap; font-size:12px; }
.caption { top:0; font-size:11px; }
.current { color:var(--focus); }
.current .caption {
    top:1px; left:50%; transform:translateX(-50%); width:max-content; line-height:13px; padding:0 5px;
    color:#281f13; background:var(--focus); border-radius:3px; box-shadow:0 0 0 1px #151821;
    text-shadow:none; -webkit-text-stroke:0;
}
.held { color:#c5cedf; --card:#a6bad780; }
.held .caption { font-size:10px; line-height:16px; }
.held .rim { animation:ready-rim 2.4s ease-in-out infinite; pointer-events:none; }
.held img { filter:saturate(.75) brightness(.89); }
.picture { position:absolute; top:24px; left:50%; transform:translateX(-50%); width:36px; height:36px;
    border:1px solid #b7c0c9; background:#18202b; border-radius:5px; box-shadow:0 0 0 1px #151821,0 1px 3px #0008; }
:is(.current,.held) .picture { width:44px; height:44px; top:16px; border-color:currentColor; }
.current .picture { border-width:2px; }
.picture img { display:block; width:100%; height:100%; border-radius:3px; }
.picture kbd {
    position:absolute; right:-5px; bottom:-3px; padding:0 3px; min-width:16px;
    background:#1b2029; color:#f3f4f6; border:1px solid #89949e; border-radius:4px;
    font:600 11px/14px "Segoe UI",sans-serif; text-align:center; box-shadow:0 1px 2px #0008;
}
:is(.current,.held) kbd { color:inherit; line-height:16px; min-width:18px; font-size:12px; }
.current kbd { border-color:var(--focus); }
.skill-label { top:63px; overflow:hidden; text-overflow:ellipsis; }
:is(.current,.held) .skill-label { font-size:13px; }
.note .skill-label.long { font-size:11px; }
.cooling img { filter:saturate(.65) brightness(.77); }
.cooling .skill-label { color:#ccd2d9; }
.veil { position:absolute; inset:0; border-radius:3px; display:grid; place-items:center;
    background:conic-gradient(#101622bf var(--remaining), #0b101b22 0);
    font:700 12px/1 "Segoe UI",sans-serif; padding-bottom:3px; color:white; }
.current .veil { font-size:14px; }
.note .mdi { position:absolute; top:32px; font-size:15px; color:#d4d9df; line-height:16px; }
.right .note .mdi { left:-7px; }
.left .note .mdi { right:-7px; }
.phrase { top:19px; height:45px; border-radius:6px; background:#a49bc322; border:1px solid #b2a9d0a6; }
.round { position:absolute; top:2px; left:50%; transform:translateX(-50%); padding:0 4px; z-index:2;
    font:600 10px/13px "Segoe UI",sans-serif; color:#eae7f8; background:#383549; border:1px solid var(--line); border-radius:4px; }
.current .round { top:16px; line-height:11px; left:auto; right:-2px; transform:none; }
.vertical :is(.note,.pocket) { top:auto; width:100%; }
.vertical .picture { left:28px; top:50%; transform:translate(-50%,-50%); }
.vertical :is(.skill-label,.caption) { width:calc(100% - 60px); left:56px; text-align:left; }
.vertical .skill-label { top:17px; }
.vertical :is(.current,.held) .skill-label { top:25px; }
.vertical .caption { top:8px; }
.vertical .current .caption { width:max-content; transform:none; }
.vertical.no-labels .caption { display:none; }
.vertical.no-labels .current .picture::after {
    content:""; position:absolute; left:calc(100% + 6px); top:50%; transform:translateY(-50%);
    border-block:5px solid transparent; border-right:6px solid var(--focus); filter:drop-shadow(0 0 1px #151821);
}
.vertical .note .mdi { left:21px; }
.down .note .mdi { top:-8px; }
.up .note .mdi { top:auto; bottom:-8px; }
.vertical .phrase { left:3px; top:auto; width:50px; }
.vertical .round { top:0; left:auto; right:calc(100% - 54px); transform:none; }

/* The face tilts while keys, cooldowns and labels remain upright. */
.pocket { --card:#95c9e7; --tilt:var(--angle); }
.pocket .caption { color:var(--card); font-size:11px; }
.pocket .picture { top:20px; width:34px; height:39px; border:none; box-shadow:none; background:transparent; }
.pocket .picture::before, .face, .rim { display:block; position:absolute; inset:0; border-radius:5px; }
.pocket .picture::before { content:""; border:1px solid #93a2b5; background:#27303e; transform:rotate(calc(-1 * var(--tilt))); box-shadow:0 0 0 1px #111924; }
.face { padding:3px 1px; border:1px solid var(--card); background:#252f3d; box-shadow:0 0 0 1px #0c1621,0 1px 3px #0008;
    transform:rotate(var(--tilt)); transform-origin:50% 50%; }
.face img { border-radius:2px; object-fit:contain; }
.pocket:not(.ready) .face { filter:saturate(.35) brightness(.66); }
.pocket:not(.ready) .skill-label, .pocket:not(.ready) .caption { color:#c0c6cf; }
.pocket .veil { background:#11192b60; }
.pocket .picture kbd { bottom:-2px; }
.pocket.ready :is(.skill-label,kbd) { color:var(--card); }
.pocket.ready .picture kbd { border-color:var(--card); }
.pocket.ready .face { animation:draw-card .42s cubic-bezier(.18,.8,.35,1) both; }
.pocket.ready .rim { animation:ready-rim 2.4s ease-in-out infinite; }
.vertical .pocket .picture { top:50%; }
.vertical .pocket .caption { top:8px; }
.vertical .pocket .skill-label { top:25px; }
.vertical.no-labels .held .caption { display:block; top:16px; left:0; width:57px; text-align:center; z-index:1; font-size:10px; }
.optional .picture::before { transform:rotate(calc(var(--tilt) * .33)); }
.optional .picture kbd { right:auto; left:-6px; }
.left .optional .picture kbd, .vertical .optional .picture kbd { left:auto; right:-6px; }
.vertical.down .stacked .optional .picture kbd { bottom:auto; top:-1px; }
.stacked .optional .picture { width:33px; height:37px; }
.rail:not(.vertical) .stacked .optional .skill-label {
    width:34px; left:13px; font-size:10px; letter-spacing:-.25px;
}
.rail:not(.vertical) .stacked .optional .skill-label.long {
    left:9px; width:42px; font-size:10px; letter-spacing:0; transform:scaleX(.75);
}
.rail.right .with-held .optional .skill-label { margin-left:-9px; }
.rail.left .with-held .optional .skill-label { margin-left:9px; }
.rail.right .stacked .optional .caption { left:-6px; }
.rail.left .stacked .optional .caption { left:6px; }
.vertical .stacked .optional .skill-label { top:16px; }
.vertical .stacked .optional .caption:not(:empty) { top:1px; }
.vertical .stacked .optional .caption:not(:empty) ~ .skill-label { top:18px; }
.vertical.up .stacked .optional .caption:not(:empty) { top:31px; }
.vertical.up .stacked .optional .caption:not(:empty) ~ .skill-label { top:14px; }
.vertical .optional .face { width:32px; height:35px; left:1px; top:2px; }
@keyframes draw-card {
    0% { translate:0 3px; rotate:calc(-1 * var(--tilt)); }
    60% { translate:0 -3px; }
    100% { translate:0 -1px; rotate:0deg; }
}
@keyframes ready-rim {
    0%, 100% { box-shadow:0 0 0 1px var(--card); opacity:.45; }
    50% { box-shadow:0 0 0 1px var(--card),0 0 6px var(--card); opacity:.9; }
}
@media (prefers-reduced-motion: reduce) { .held .rim, .pocket.ready :is(.face,.rim) { animation:none; } }
.clear-card { display:flex; align-items:center; width:286px; height:64px; border:1px solid #7c858e;
    background:rgba(25,31,37,.92); box-shadow:0 2px 5px #0004; border-radius:6px; }
.grade { width:66px; color:var(--warm); font: 600 23px/36px "Segoe UI",sans-serif; text-align:center; border-right:1px solid #ffffff28; }
.summary { margin-left:14px; }
.title { font-weight:600; font-size:14px; line-height:22px; }
.metrics { display:flex; align-items:baseline; gap:5px; line-height:19px; color:#c6cdd4; font-size:12px; }
.metrics span { margin-left:9px; }
.metrics b { color:#f1f3f5; font-weight:600; font-size:13px; }
@media (prefers-reduced-motion: reduce) { .timeline-visual * { transition:none; } }
</style>
