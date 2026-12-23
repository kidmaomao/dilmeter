<template>
    <div ref="root" class="timeline-visual">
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
            :style="{ width: box.width + 'px', height: box.height + 'px' }" :aria-label="t('时间轴提醒')">
            <div v-if="buffs.length" class="buff-row" :style="{height:fan.buffHeight+'px'}">
                <div v-for="b in shownBuffs" :key="b.id+'-'+b.renewedAtMs" class="mini buff"
                    :style="{'--accent':b.color}" :class="{ ending: b.ending, inactive: b.cooling, renewed:b.renewing }">
                    <TimelineBuffWing v-if="b.style!=='plain'" :kind="b.style" :left="true" :renewing="b.renewing" :warning="b.ending && !b.renewing" />
                    <img :src="icon(b.id)" alt="" @error="missing" />
                    <span class="mini-name" v-if="frame.labels">{{ b.name }}</span>
                    <b v-else-if="b.key">{{ b.key }}</b>
                    <span>{{ b.text }}</span>
                    <span v-if="b.id === frame.buff?.id && forecast.covered && !b.ending" class="coverage">{{ forecast.covered }}{{ t("招") }}</span>
                    <TimelineBuffWing v-if="b.style!=='plain'" :kind="b.style" :left="false" :renewing="b.renewing" :warning="b.ending && !b.renewing" />
                </div>
                <span v-if="buffs.length > shownBuffs.length" class="overflow">+{{ buffs.length - shownBuffs.length }}</span>
            </div>
            <div v-if="fan.lane" class="lane" :style="point(36 - fan.dx, 42 - fan.dy)">
                <span v-if="pulse" :key="'beat-'+pulse.at" class="cast-beat" :class="pulse.kind"
                    aria-hidden="true" @animationend.self="pulse=undefined"></span>
                <img v-if="echo" :key="'cast-' + echo.at" class="cast-echo" :src="icon(echo.id)"
                    alt="" aria-hidden="true" @animationend="echo = undefined" @error="missing" />
                <strong v-if="cards.length" class="heading reserve-heading" :style="fanTitle">{{ t("备用") }}</strong>
                <div v-for="card in cards" :key="card.id" class="pocket" :class="{ ready: !card.timer }"
                    :data-skill="card.id" :style="cardPosition(card.slot)" :aria-label="[t('备用'), card.name, card.timer].join(' ')">
                    <span class="picture">
                        <span class="face">
                            <img :src="icon(card.id)" alt="" draggable="false" @error="missing" />
                            <span class="rim"></span>
                        </span>
                        <b v-if="card.timer" class="veil">{{ card.timer }}</b>
                        <span v-if="card.energy != null && card.energy >= 0" class="charge-track" :aria-label="t('充能') + card.energy + '%'">
                            <i :style="{width: card.energy + '%'}"></i>
                        </span>
                        <kbd v-if="card.key">{{ card.key }}</kbd>
                    </span>
                    <span v-if="frame.labels && frame.queueLabels && cards.length === 1" class="skill-label">{{ timelineLabel(card.name, 4) }}</span>
                </div>
                <strong v-if="fan.held" class="heading held-heading" :style="heldTitle">{{ t("0 号位") }}</strong>
                <div v-for="s in notes" :key="s.position ?? s.id" class="note" :data-skill="s.id" :data-position="s.position"
                    :class="{ current: s.index === 0, held: s.index < 0, cooling: s.timer, queued: s.index > 0 }"
                    :style="position(s.index)" :aria-current="s.index === 0 ? 'step' : undefined"
                    :aria-label="[s.index < 0 ? t('0 号位') : '', s.name, s.key, s.timer].filter(Boolean).join(' ')">
                    <i v-if="s.index === 1" class="mdi" :class="'mdi-chevron-' + direction" aria-hidden="true"></i>
                    <strong v-if="!s.index" class="caption">{{ t(caption) }}</strong>
                    <span class="picture">
                        <img :src="icon(s.id)" alt="" draggable="false" @error="missing" />
                        <span v-if="s.index < 0" class="rim"></span>
                        <b v-if="s.timer" class="veil" :style="{ '--remaining': s.fraction + 'turn' }">{{ s.timer }}</b>
                        <span v-if="s.energy != null && s.energy >= 0" class="charge-track" :aria-label="t('充能') + s.energy + '%'">
                            <i :style="{width: s.energy + '%'}"></i>
                        </span>
                        <kbd v-if="s.key">{{ s.key }}</kbd>
                        <span v-if="s.round" class="round">{{ s.round }}</span>
                    </span>
                    <span v-if="s.label" class="skill-label" :class="{ long: s.label.length > (s.index ? 3 : 5) }">{{ s.label }}</span>
                </div>
            </div>
        </section>
    </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from "vue";
import TimelineBuffWing from "./TimelineBuffWing.vue";
import { timelineBuffColors, type TimelineCharge } from "@/timelineReminder";
import { timelineFan, timelineForecast, timelineGrade, timelineLabel, timelineSize, type TimelineFrame } from "@/timelineReminder";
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
const point = (x: number, y: number) => ({ left: x + "px", top: y + "px" });
function position(index: number) {
    const { vertical, sign } = fan.value;
    if (index < 0) {
        const i = -index - 1;
        return { ...(vertical ? point(i * 25, -sign * fan.value.stack) : point(-sign * 56, i * 29)), zIndex: 40 - i };
    }
    const distance = !index ? 0 : sign * (vertical ? 58 + (index - 1) * 46 : 56 + (index - 1) * 42);
    return { ...(vertical ? point(0, distance) : point(distance, 0)),
        opacity: index ? Math.max(.44, 1 - index * .095) : 1, zIndex: index ? 10 - index : 50 };
}
const heldTitle = computed(() => {
    const { vertical, sign } = fan.value;
    return vertical ? point(0, -sign * fan.value.stack - 31) : point(-sign * 56, -35);
});
const fanCenter = computed(() => {
    const { vertical, sign, stack, fanWidth } = fan.value;
    return vertical ? { x: Math.max(0, fanWidth / 2 - 36), y: -sign * (stack + 80) } :
        { x: -sign * (36 + stack + fanWidth / 2), y: 0 };
});
const fanTitle = computed(() => {
    const { x, y } = fanCenter.value;
    return point(x, y - 35);
});
function cardPosition(slot: number) {
    const { x, y } = fanCenter.value;
    const half = (fan.value.reserves - 1) / 2;
    const offset = slot - half;
    const arc = half ? offset / half : 0;
    return { ...point(x + offset * 22, y + arc * arc * 6), "--depth": 40 - Math.round(Math.abs(offset) * 2),
        "--tilt": (half ? arc * 25 : -14) + "deg" };
}

// Animate the accepted cast, even if the next recommendation has the same
// id. Deadlines and regular frame updates never retrigger the effect.
const root = ref<HTMLElement>();
const echo = ref<{ id: number; at: number }>();
const pulse = ref<{ at:number; kind:string }>();
watch(() => props.frame.lastAtMs, at => {
    if (!at || !root.value || window.matchMedia("(prefers-reduced-motion: reduce)").matches) return;
    const reserve=props.frame.reserves?.some(s=>s.id===props.frame.lastId);
    if (!reserve && props.frame.lastEffect) pulse.value={at,kind:props.frame.lastEffect};
    const target = props.frame.lastPosition && !reserve ? '[data-position="' + props.frame.lastPosition + '"]' :
        '[data-skill="' + props.frame.lastId + '"]';
    const card = root.value.querySelector(target + ' .picture');
    // A consumed zero-CD step may no longer have a card. Briefly show
    // that skill's icon instead of crediting the new recommendation.
    if (!card) {
        if (props.frame.lastId) echo.value = { id: props.frame.lastId, at };
        return;
    }
    echo.value = undefined;
    if (reserve) {
        card.animate([{translate:"0 0"},{translate:"4px -10px",rotate:"8deg",scale:1.14,filter:"brightness(1.4)",offset:.42},
            {translate:"0 0",rotate:"0deg",scale:1}], {duration:340,easing:"ease-out"});
        return;
    }
    card.animate([
        { scale: "1" }, { scale: ".9", offset: .2 }, { scale: "1.13", offset: .52, filter: "brightness(1.32)" }, { scale: "1" },
    ], { duration: 260, easing: "ease-out" });
}, { flush: "post" });
const buffs = computed(() => (props.frame.buffs ?? []).map(b => {
    const left = (b.endsAtMs - props.now) / 1000;
    const cd = (b.readyAtMs - props.now) / 1000;
    const cooling = !b.untimed && left <= 0 && cd > 0;
    const ending = !b.untimed && !cooling && left <= b.lead;
    const text = b.untimed ? t("生效中") : left > 0 ? seconds(left) : cooling ? "CD " + seconds(cd) : t("待补");
    const style=b.buffStyle||"plain";
    const color=b.buffColor && /^#[0-9a-f]{6}$/i.test(b.buffColor) ? b.buffColor : timelineBuffColors[style];
    const renewing=style!=="plain" && !!b.renewedAtMs && props.now>=b.renewedAtMs && props.now-b.renewedAtMs<1150;
    return { ...b, style,color,renewing,text, ending, cooling, order: b.untimed ? Infinity : cooling ? b.readyAtMs : Math.max(props.now, b.endsAtMs) };
}));
const shownBuffs = computed(() => {
    const list = buffs.value;
    const minWidth = (props.frame.labels ? 112 : 78) + (fan.value.buffHeight>22 ? 76 : 0);
    if (list.length * minWidth <= box.value.width - 8) return list;
    const count = Math.max(1, Math.floor((box.value.width - 34) / minWidth));
    return [...list].sort((a,b) => Number(b.renewing) - Number(a.renewing) || Number(b.ending) - Number(a.ending) || a.order - b.order).slice(0, count);
});
function chargeText(s: TimelineCharge) {
    if (s.energy == null || s.energy >= 100) return "";
    return s.energy < 0 ? t("待测") : s.energy + "%";
}
const cards = computed(() => (props.frame.reserves ?? []).map((s, slot) => {
    const cd = (s.readyAtMs - props.now) / 1000;
    return { ...s, slot, timer: cd > 0 ? seconds(cd) : chargeText(s) };
}));
const slots = computed(() => props.frame.slots.map((s,i) => {
    const left = (s.readyAtMs - props.now) / 1000;
    const energy = chargeText(s);
    const count = s.repeat > 1 ? s.repeat : (s.groupRepeat ?? 1);
    const pass = s.repeat > 1 ? s.pass : (s.round ?? 1);
    const round = count <= 1 ? "" : i && pass === 1 ? "×" + count : pass + "/" + count;
    const showName = props.frame.labels && (!i || props.frame.queueLabels);
    const label = showName ? timelineLabel(s.name, vertical.value ? 7 : i ? 4 : 6) : "";
    return { ...s, index: i, label, round, timer: left > 0 ? seconds(left) : energy,
        fraction: Math.min(1, Math.max(0, left / Math.max(.1, s.cd))) };
}));
const notes = computed(() => {
    const held = (props.frame.held ?? []).map((s,i) => ({
        ...s, index: -i - 1, label: "", timer: "", fraction: 0, round: "", energy: undefined,
    }));
    return [...held, ...slots.value];
});
const caption = computed(() => {
    if ((props.frame.feedbackUntil ?? 0) > props.now) {
        if (props.frame.feedback === "gap") return "节奏中断";
    }
    if (slots.value[0]?.energy != null && slots.value[0].energy < 100 && slots.value[0].readyAtMs <= props.now) return "等待能量";
    return slots.value[0]?.timer ? "等待冷却" : "当前";
});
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
.heading, .caption, .mini, .overflow, .skill-label, .veil, .note .mdi {
    text-shadow: 0 1px 2px #05080e, 0 0 3px #05080e;
    -webkit-text-stroke: 2px rgba(12,16,22,.85); paint-order:stroke fill;
}
.mini { display:flex; align-items:center; gap:4px; min-width:0; height:22px;
    font-size:11px; line-height:18px; white-space:nowrap; font-weight:600; }
.mini img { width:16px; height:16px; border-radius:3px; box-shadow:0 0 0 1px #131822; }
.mini-name { min-width:0; overflow:hidden; text-overflow:ellipsis; }
.mini b { font:600 12px/1 "Segoe UI",sans-serif; }
.buff { color:var(--accent,var(--mint)); flex:0 1 auto; }
.buff img, .buff > span:not(.mini-name), .buff > b { flex-shrink:0; }
.buff.renewed img { animation:bless .65s ease-out; }
@keyframes bless { 30% {scale:1.17;box-shadow:0 0 7px currentColor;filter:brightness(1.25);} }
.buff .mini-name { max-width:72px; }
.buff .coverage { color:#d4e7e3; }
.inactive, .overflow { color:#c1cbd3; }
.ending { color:var(--warm); }
.rail { position:relative; }
.lane, .note, .pocket, .heading { position:absolute; }
.cast-beat {position:absolute;z-index:56;inset:-27px;width:54px;height:54px;pointer-events:none;
    border-radius:9px;color:#9edfff;animation:beat-cut .38s ease-out both;}
.cast-beat:not(.tap)::before, .cast-beat.finish::after {content:"";position:absolute;inset:26px -9px auto;height:2px;
    transform:rotate(-31deg);background:linear-gradient(90deg,transparent,currentColor,#fff,currentColor,transparent);filter:drop-shadow(0 0 3px currentColor);}
.cast-beat.tap {color:#9affe0;border:1px solid;animation-duration:.23s;}
.cast-beat.finish {color:#ffda87;border:1px solid;border-radius:50%;animation-duration:.59s;}
.cast-beat.finish::after {transform:rotate(24deg);}
@keyframes beat-cut {from {opacity:0;scale:.45;} 23% {opacity:1;scale:.92;} to {opacity:0;scale:1.3;} }
@media (prefers-reduced-motion:reduce) { .buff.renewed img {animation:none;} }
.note, .pocket { width:0; height:0; }
.queued, .held, .pocket { transition:left .2s ease-out, top .2s ease-out, opacity .2s; }
.heading, .caption, .skill-label {
    position:absolute; font-size:11px; font-weight:600; line-height:14px; white-space:nowrap;
}
.heading { transform:translate(-50%,-50%); color:#cbd6e7; }
.reserve-heading { color:#abdef5; }
.picture {
    position:absolute; display:block; width:32px; height:32px; left:-16px; top:-16px;
    border:1px solid #aab6c8; background:#18202b; border-radius:5px;
    box-shadow:0 0 0 1px #121821,0 2px 4px #0008;
}
.picture img { display:block; width:100%; height:100%; border-radius:3px; }
.picture kbd, .round {
    position:absolute; right:-4px; bottom:-4px; min-width:13px; padding:0 2px;
    background:#1b2029; color:#f3f4f6; border:1px solid #89949e; border-radius:3px;
    font:600 10px/12px "Segoe UI",sans-serif; text-align:center; box-shadow:0 1px 2px #0008;
}
.round { left:-5px; top:-5px; right:auto; bottom:auto; color:#eae7f8; background:#363344; }
.current { color:var(--focus); }
.current .picture { width:46px; height:46px; left:-23px; top:-23px; border:2px solid;
    box-shadow:0 0 0 1px #191c22,0 0 10px #ffcd634d; animation:deal .2s ease-out; }
.current .picture::after { content:""; position:absolute; inset:-7px; border:1px solid #f6d28b40;
    background:#f6d28b0b; border-radius:8px; z-index:-1; }
.current :is(kbd,.round) { color:var(--focus); border-color:currentColor; font-size:11px; line-height:14px; min-width:16px; }
.current .round { top:-4px; left:-7px; }
.caption {
    top:-41px; left:0; transform:translateX(-50%); width:max-content; padding:0 5px;
    color:#281f13; background:var(--focus); border-radius:3px; box-shadow:0 0 0 1px #151821;
    text-shadow:none; -webkit-text-stroke:0;
}
.skill-label { top:22px; width:42px; left:-21px; text-align:center; overflow:hidden; text-overflow:ellipsis; }
.queued .skill-label.long { font-size:10px; }
.current .skill-label { top:29px; left:-34px; width:68px; font-size:13px; }
.current .skill-label.long { font-size:11px; }
.queued img { filter:saturate(.85); }
.cooling img { filter:saturate(.67) brightness(.72); }
.cooling .skill-label { color:#dae2eb; }
.veil { position:absolute; inset:0; border-radius:3px; display:grid; place-items:center;
    background:conic-gradient(#101622b3 var(--remaining), #0b101b26 0);
    font:700 12px/1 "Segoe UI",sans-serif; padding-bottom:2px; color:white; }
.current .veil { font-size:15px; }
.current.cooling { --focus:#bdcbd9; }
.current.cooling .picture { box-shadow:0 0 0 1px #191c22; }
.current.cooling .picture::after { display:none; }
.charge-track { position:absolute; left:2px; right:10px; bottom:2px; z-index:41; height:3px; border-radius:2px;
    overflow:hidden; box-shadow:0 0 0 1px #071827c9; background:#0a2534; pointer-events:none; }
.charge-track i { display:block; height:100%; background:#75dafa; }
.picture .charge-track:last-child { right:2px; }
.note .picture kbd { z-index:42; }
.pocket .charge-track { bottom:11px; right:2px; }
.note .mdi { position:absolute; font-size:14px; color:#bfc8d4; line-height:14px; }
.right .note .mdi { left:-29px; top:-7px; }
.left .note .mdi { right:-29px; top:-7px; }
.down .note .mdi { top:-29px; left:-7px; }
.up .note .mdi { bottom:-29px; left:-7px; }
.vertical .note .skill-label { left:27px; top:-6px; width:92px; text-align:left; }
.vertical .queued .skill-label.long { font-size:11px; }
.vertical .current .skill-label { left:35px; top:3px; width:86px; }
.vertical .caption { left:35px; top:-18px; transform:none; }
.vertical.no-labels .caption { display:none; }
.held { --card:#b5c7e3; color:#d5dfee; }
.held .picture { width:36px; height:36px; top:-18px; left:-18px; border-color:#ccd7e9;
    box-shadow:0 0 0 1px #192132,0 3px 5px #050913aa; }
.held img { filter:saturate(.82); }
.pocket { --card:#95d2ef; }
.pocket .picture { top:-17px; left:-15px; width:30px; height:34px; background:none; border:0; box-shadow:none; }
.face, .rim { position:absolute; inset:0; display:block; border-radius:4px; }
.face { z-index:var(--depth); padding:2px 1px; border:1px solid var(--card); background:#252f3d;
    box-shadow:0 0 0 1px #0c1621,0 2px 4px #0009; transform:rotate(var(--tilt)); }
.pocket:not(.ready) .face { filter:saturate(.5) brightness(.64); }
.pocket .veil { z-index:41; background:transparent; font-size:10px; }
.pocket .picture kbd { z-index:42; bottom:-4px; right:50%; transform:translateX(50%); }
.pocket .skill-label { top:26px; width:54px; left:-27px; }
.pocket.ready :is(.skill-label,kbd) { color:var(--card); }
.pocket.ready kbd { border-color:var(--card); }
.pocket.ready .face { animation:deal .3s ease-out; }
.pocket.ready .rim { animation:ready-rim 2.4s ease-in-out infinite; }
/* A held card settles once, even through multiple repeats of its opener. */
.held .rim { animation:park-card .38s ease-out; }
@keyframes park-card {
    0% { opacity:0; }
    52% { opacity:1; box-shadow:0 0 0 1px var(--card),0 0 7px var(--card); }
    100% { opacity:0; box-shadow:0 0 0 1px var(--card); }
}
.cast-echo { position:absolute; z-index:55; left:-20px; top:-20px; width:40px; height:40px;
    border-radius:3px; animation:cast-away .23s ease-out forwards; }
@keyframes cast-away {
    from { scale:.95; opacity:1; }
    to { scale:1.2; opacity:0; }
}
@keyframes deal {
    0% { scale:.9; filter:brightness(1.18); }
    60% { scale:1.05; }
    100% { scale:1; }
}
@keyframes ready-rim {
    0%, 100% { box-shadow:0 0 0 1px var(--card); opacity:.38; }
    50% { box-shadow:0 0 0 1px var(--card),0 0 6px var(--card); opacity:.86; }
}
.clear-card { display:flex; align-items:center; width:286px; height:64px; border:1px solid #7c858e;
    background:rgba(25,31,37,.92); box-shadow:0 2px 5px #0004; border-radius:6px; }
.grade { width:66px; color:var(--warm); font: 600 23px/36px "Segoe UI",sans-serif; text-align:center; border-right:1px solid #ffffff28; }
.summary { margin-left:14px; }
.title { font-weight:600; font-size:14px; line-height:22px; }
.metrics { display:flex; align-items:baseline; gap:5px; line-height:19px; color:#c6cdd4; font-size:12px; }
.metrics span { margin-left:9px; }
.metrics b { color:#f1f3f5; font-weight:600; font-size:13px; }
@media (prefers-reduced-motion: reduce) { .timeline-visual * { transition:none !important; animation:none !important; } }
</style>
