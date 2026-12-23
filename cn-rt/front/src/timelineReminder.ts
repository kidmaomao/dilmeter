import { DARK_ENERGY_SKILL_ID, HOLY_ENERGY_SKILL_ID } from "./skillEnergy";

export type TimelineKind = "fixed" | "variable" | "buff";
export type TimelineDirection = "right" | "left" | "down" | "up";
export type TimelineDemo = "normal" | "hold" | "reserve";
export const timelineTones = ["glide", "tap", "finish", "ready", "recall", "bloom", "harp"] as const;
export type TimelineTone = typeof timelineTones[number];
export const timelineBuffColors = { plain: "#a4dcca", song: "#83ffdb", bow: "#b0ef94", mage: "#c3a6ff", armor: "#8ed4ff" };
export type TimelineBuffStyle = keyof typeof timelineBuffColors;
export type TimelineSoundMode = TimelineTone | "auto" | "none" | "default" | "custom";
export type TimelineSoundKey = "castSound" | "readySound" | "warnSound" | "renewSound";
export interface TimelineSoundChoice {
    soundMode: TimelineSoundMode;
    customSoundId?: string;
    customSoundName?: string;
}
export interface TimelineAudio {
    enabled: boolean; volume: number; quietSeconds: number;
};
function normalizeAudio(raw?: Partial<TimelineAudio>): TimelineAudio {
    return {
        enabled: raw?.enabled !== false, volume: Math.round(bounded(raw?.volume, 0, 100, 55)),
        quietSeconds: Math.round(bounded(raw?.quietSeconds, 0, 86400, 3) * 10) / 10,
    };
}
export function timelineAudible(sound: TimelineSoundChoice, cd: number, audio: TimelineAudio) {
    if (!audio.enabled || audio.volume <= 0 || sound.soundMode === "none") return false;
    if (sound.soundMode === "custom") return !!sound.customSoundId;
    return sound.soundMode !== "auto" || cd > audio.quietSeconds;
}
function normalizeSound(raw: TimelineSoundChoice | undefined, fallback: TimelineSoundMode): TimelineSoundChoice {
    const mode = raw?.soundMode ?? fallback;
    const result: TimelineSoundChoice = { soundMode: ["auto","none","default","custom",...timelineTones].includes(mode) ? mode : "none" };
    if (typeof raw?.customSoundId === "string" && /^[0-9a-f]{64}$/.test(raw.customSoundId)) {
        result.customSoundId = raw.customSoundId;
        result.customSoundName = String(raw.customSoundName || "").slice(0, 100);
    }
    return result;
}
export interface TimelineSkill {
    castSound: TimelineSoundChoice;
    readySound: TimelineSoundChoice;
    warnSound: TimelineSoundChoice;
    renewSound: TimelineSoundChoice;
    readyLead: number;
    buffStyle?: TimelineBuffStyle;
    buffColor?: string;
    reserve?: boolean;
    id: number;
    name: string;
    key: string;
    type: TimelineKind;
    cd: number;
    priority: number;
    link: boolean;
    repeat: number;
    groupRepeat?: number;
    duration: number;
    lead: number;
    ccId?: number;
}

export interface TimelineSettings {
    audio: TimelineAudio;
    direction: TimelineDirection;
    enabled: boolean;
    x: number;
    y: number;
    count: number;
    labels: boolean;
    queueLabels?: boolean;
    beat: number;
    coverage: string;
    showResult: boolean;
    plan: TimelineSkill[];
}

export interface TimelineCharge {
    energy?: number;
}

export function timelineChargeKind(id: number) {
    if (id === HOLY_ENERGY_SKILL_ID) return "charge";
    if (id === DARK_ENERGY_SKILL_ID) return "hybrid";
}

export function timelineWaitingForCharge(s: TimelineCharge) {
    return s.energy != null && s.energy < 100;
}

interface TimelineSlot extends TimelineSkill, TimelineCharge {
    position?: number;
    group: number;
    pass: number;
    round?: number;
    casts: number;
    cycle: number;
    readyAtMs: number;
    groupReadyMs: number;
}

interface TimelineBuff {
    buffStyle?: TimelineBuffStyle;
    buffColor?: string;
    renewedAtMs?: number;
    id: number;
    name: string;
    key: string;
    lead: number;
    readyAtMs: number;
    endsAtMs: number;
    untimed?: boolean;
}

export interface TimelineFrame {
    direction: TimelineDirection;
    reserves?: (TimelineCharge & { id: number; name: string; key: string; readyAtMs: number })[];
    held?: { position?: number; id: number; name: string; key: string; sinceMs: number }[];
    buffs?: TimelineBuff[];
    x: number;
    y: number;
    count: number;
    labels: boolean;
    queueLabels?: boolean;
    beat: number;
    locked: boolean;
    slots: TimelineSlot[];
    buff?: TimelineBuff;
    result?: { hits: number; total: number; peak: number; endsAtMs: number };
    previewExpiresAtMs?: number;
    lastId?: number;
    lastPosition?: number;
    lastAtMs?: number;
    lastEffect?: "glide" | "tap" | "finish";
    feedback?: string;
    feedbackUntil?: number;
}

export const TIMELINE_LIMIT = 36;
export const TIMELINE_MAX_REPEAT = 99;

function normalizeTimelineCharge(s: TimelineSkill) {
    const kind = s.type === "buff" ? undefined : timelineChargeKind(s.id);
    if (kind === "charge") {
        s.cd = 0;
        s.type = "fixed";
    }
    if (kind === "hybrid" && s.cd <= 0) s.cd = 36;
    if (kind) s.readyLead = 0;
    return s;
}

export function timelineSkill(id: number, name: string, key = "", cd = 0, priority = 3,
    type: TimelineKind = "fixed"): TimelineSkill {
    return normalizeTimelineCharge({ id, name: name.trim().slice(0, 12) || String(id), key, cd, priority, type,
        castSound:{soundMode:"auto"}, readySound:{soundMode:"none"}, warnSound:{soundMode:"auto"}, renewSound:{soundMode:"auto"},
        readyLead: .5, buffStyle: id === 59002 ? "song" : "plain",
        duration: 60, lead: 5, link: false, repeat: 1, groupRepeat: 1 });
}

export function defaultTimeline(): TimelineSettings {
    return {
        audio: normalizeAudio(),
        direction: "right", enabled: false, x: 600, y: 410, labels: true, queueLabels: false, count: 7, beat: 2, coverage: "auto", showResult: true,
        plan: [
            { ...timelineSkill(59041, "闪电链", "2", 17, 1), link: true },
            timelineSkill(59040, "龙炎", "3", 10, 1),
            timelineSkill(30102, "雷击", "1", 0, 3),
            timelineSkill(DARK_ENERGY_SKILL_ID, "烬燃", "4", 36, 2),
            { ...timelineSkill(59042, "暴风雪", "5", 60), reserve: true },
        ],
    };
}

function bounded(n: unknown, min: number, max: number, fallback: number): number {
    return typeof n === "number" && Number.isFinite(n) ? Math.max(min, Math.min(max, n)) : fallback;
}

// The removed skill-bar queue used a different schema. Never enable a
// timeline for a profile that lacks an explicit, valid rotation.
export function normalizeTimeline(value?: Partial<TimelineSettings> | null): TimelineSettings {
    if (!Array.isArray(value?.plan) || !value.plan.length || value.plan.length > TIMELINE_LIMIT) return defaultTimeline();
    const plan: TimelineSkill[] = [];
    for (const row of value.plan) {
        if (!row || !Number.isInteger(row.id) || row.id < 1 || row.id > 65535) return defaultTimeline();
        const base = plan.find(s => s.id === row.id);
        if (base) {
            if (base.type === "buff" || row.type === "buff" || base.reserve || row.reserve) return defaultTimeline();
            plan.push({ ...base, link: row.link === true,
                repeat: Math.round(bounded(row.repeat, 1, TIMELINE_MAX_REPEAT, 1)),
                groupRepeat: Math.round(bounded(row.groupRepeat, 1, TIMELINE_MAX_REPEAT, 1)) });
            continue;
        }
        const key = String(row.key ?? "").trim().toUpperCase();
        const s = timelineSkill(row.id, String(row.name || row.id),
            /^[A-Z0-9]$/.test(key) && !plan.some(s => s.key === key) ? key : "");
        s.cd = bounded(row.cd, 0, 86400, 0);
        s.castSound = normalizeSound(row.castSound, "auto");
        s.readySound = normalizeSound(row.readySound, "none");
        s.warnSound = normalizeSound(row.warnSound, "auto");
        s.renewSound = normalizeSound(row.renewSound, "auto");
        s.readyLead = Math.round(bounded(row.readyLead, 0, 60, .5) * 10) / 10;
        if (row.buffStyle && Object.prototype.hasOwnProperty.call(timelineBuffColors, row.buffStyle)) s.buffStyle = row.buffStyle;
        if (row.buffColor && /^#[0-9a-f]{6}$/i.test(row.buffColor)) s.buffColor = row.buffColor;
        s.priority = Math.round(bounded(row.priority, 1, TIMELINE_LIMIT, TIMELINE_LIMIT));
        s.type = row.type === "variable" || row.type === "buff" ? row.type : "fixed";
        s.duration = bounded(row.duration, .1, 86400, 60);
        if (s.type === "buff" && row.ccId) s.ccId = Math.round(bounded(row.ccId, 0, 4294967295, 0));
        const leadMax = s.ccId ? 86400 : s.duration - .1;
        if (s.type !== "buff" && (row.reserve === true || row.id === (value as { reserveId?: number }).reserveId)) s.reserve = true;
        s.lead = Math.round(bounded(row.lead, 0, leadMax, Math.min(5, leadMax)) * 10) / 10;
        s.link = row.link === true;
        s.repeat = Math.round(bounded(row.repeat, 1, TIMELINE_MAX_REPEAT, 1));
        s.groupRepeat = Math.round(bounded(row.groupRepeat, 1, TIMELINE_MAX_REPEAT, 1));
        plan.push(normalizeTimelineCharge(s));
    }
    plan.forEach((s, i) => {
        if (s.type !== "buff" && !s.reserve) return;
        s.link = false;
        s.repeat = 1;
        if (i) plan[i - 1].link = false;
    });
    plan[plan.length - 1].link = false;
    // Before per-step repeats, only the chain leader's repeat was used.
    plan.forEach((s, i) => {
        const linkedToPrevious = plan[i - 1]?.link;
        if (!s.link || linkedToPrevious) s.groupRepeat = 1;
        if (value.plan![i].groupRepeat == null && (s.link || linkedToPrevious)) {
            if (!linkedToPrevious) s.groupRepeat = s.repeat;
            s.repeat = 1;
        }
    });
    const coverage = String(value.coverage ?? "auto");
    return {
        audio: normalizeAudio(value.audio),
        direction: value.direction === "up" || value.direction === "down" || value.direction === "left" ? value.direction : "right",
        enabled: value.enabled === true, x: Math.round(bounded(value.x, -32000, 32000, 600)),
        y: Math.round(bounded(value.y, -32000, 32000, 410)), count: Math.round(bounded(value.count, 3, 8, 7)),
        labels: value.labels !== false, queueLabels: value.labels !== false && value.queueLabels === true,
        showResult: value.showResult !== false,
        beat: bounded(value.beat, .25, 10, 2), plan,
        coverage: coverage === "off" || plan.some(s => s.type === "buff" && String(s.id) === coverage) ? coverage : "auto",
    };
}

export function timelineGroups(plan: TimelineSkill[]): TimelineSkill[][] {
    const groups: TimelineSkill[][] = [];
    plan.forEach((s, i) => {
        if (!plan[i - 1]?.link) groups.push([]);
        groups[groups.length - 1].push(s);
    });
    return groups;
}

export function moveTimelineGroup(plan: TimelineSkill[], target: TimelineSkill | number, delta: number) {
    const groups = timelineGroups(plan);
    const i = groups.findIndex(g => g.some(s => typeof target === "number" ? s.id === target : s === target));
    if (i < 0 || !groups[i + delta]) return plan;
    groups.splice(i + delta, 0, groups.splice(i, 1)[0]);
    return groups.flat();
}

export function timelinePriorities(plan: TimelineSkill[]) {
    return plan.filter((s,i) => !s.reserve && s.type !== "buff" && plan.findIndex(row=>row.id===s.id)===i).sort((a,b) => a.priority - b.priority);
}

// Priority is independent of the physical order used for chain links.
export function rankTimelineSkill(plan: TimelineSkill[], id: number, to: number) {
    const ordered = timelinePriorities(plan);
    const from = ordered.findIndex(s => s.id === id);
    if (from < 0 || !ordered[to] || from === to) return;
    ordered.splice(to, 0, ordered.splice(from, 1)[0]);
    ordered.forEach((s, i) => {
        for (const row of plan) if (row.id === s.id) row.priority = i+1;
    });
}

// Keep distinguishing endings in long skill names. The plan and accessible
// labels always retain the configured name.
export function timelineLabel(name: string, limit: number) {
    const chars = Array.from(name.trim());
    if (chars.length <= limit) return name;
    const start = Math.floor(limit / 2);
    return chars.slice(0, start).join("").trimEnd() + "…" + chars.slice(start + 1 - limit).join("").trimStart();
}

// Shared by the live overlay and settings preview. Mirror timelineFrame.layout
// in the native hit test, including the reserved space above the current icon.
export function timelineFan(frame: TimelineFrame) {
    const vertical = frame.direction === "down" || frame.direction === "up";
    const sign = frame.direction === "left" || frame.direction === "up" ? -1 : 1;
    const held = frame.held?.length ?? 0;
    const reserves = frame.reserves?.length ?? 0;
    const tail = Math.max(0, frame.slots.length - 1);
    const fanWidth = reserves ? 54 + (reserves - 1) * 22 : 0;
    const stack = held ? (vertical ? 64 : 48) : 0;
    const span = stack + (vertical && reserves ? 78 : fanWidth);
    const after = vertical ? tail * 46 : tail * 42 + (tail ? 6 : 0);
    const before = sign > 0 ? span : after;
    const lane = !!(frame.slots.length || held || reserves);
    const decorated = frame.buffs?.some(s => s.buffStyle && s.buffStyle !== "plain");
    const buffs = frame.buffs?.length ? (decorated ? 38 : 22) : 0;
    const dx = vertical ? 0 : -before;
    const dy = (vertical ? -before : 0) - (lane ? buffs : 0);
    const width = vertical ? Math.max(frame.labels ? 160 : 76, fanWidth, 66 + (held - 1) * 25) : 72 + span + after;
    const height = vertical ? 86 + span + after : 86 + Math.max(0, held - 1) * 29;
    return { vertical, sign, held, reserves, fanWidth, stack, span, lane, dx, dy,
        buffHeight: buffs, width: Math.max(decorated ? 214 : buffs ? 160 : 0, lane ? width : 0), height: buffs + (lane ? height : 0) };
}

export function timelineSize(frame: TimelineFrame, now: number) {
    const { dx, dy, width, height } = timelineFan(frame);
    const x = frame.x + dx, y = frame.y + dy;
    if (frame.result && frame.result.endsAtMs > now) {
        return { x: x + (width - 286) / 2, y: y + (height - 64) / 2, width: 286, height: 64 };
    }
    return { x, y, width, height };
}

export function timelineGrade(hits: number, total: number) {
    if (!total) return { grade: "—", percent: "—" };
    const pct = Math.round(hits * 1000 / total) / 10;
    return { grade: pct >= 98 ? "SSS" : pct >= 95 ? "SS" : pct >= 90 ? "S" : pct >= 80 ? "A" : "B",
        percent: pct.toFixed(1) + "%" };
}

// Server frames contain deadlines, not ticks. Interpolate coverage locally,
// including omitted passes of a repeated phrase.
export function timelineForecast(frame: TimelineFrame, now: number) {
    const left = Math.max(0, ((frame.buff?.endsAtMs ?? 0) - now) / 1000);
    const slots = frame.slots;
    const times: number[] = [];
    let next = 0;
    for (let i = 0; i < slots.length; i++) {
        const s = slots[i];
        if (timelineWaitingForCharge(s)) break;
        next = Math.max(next, (s.groupReadyMs - now) / 1000);
        times.push(next);
        next += frame.beat;
        next += (s.repeat - s.pass) * Math.max(s.cd, frame.beat);
        if (!slots.slice(i + 1).some(row => row.group === s.group)) {
            next += ((s.groupRepeat ?? 1) - (s.round ?? 1)) * s.cycle;
        }
    }
    const last = times.filter(t => t < left).length - 1;
    const span = last < 0 ? 0 : Math.min(times.length,
        last + .5 + (left - times[last]) / Math.max(.001, (times[last + 1] ?? next) - times[last]));
    return { left, span, covered: last + 1 };
}

// Both previews are built from an isolated copy. The skill order and display
// names reflect the editor even when the live reminder is switched off.
export function timelineSample(input: TimelineSettings, at: number, result = false, demo: TimelineDemo = "normal"): TimelineFrame {
    const c = normalizeTimeline(input);
    const buffs = c.plan.filter(s => s.type === "buff").map((s, i) => ({
        id: s.id, name: s.name, key: s.key, lead: s.lead, readyAtMs: 0,
        buffStyle:s.buffStyle, buffColor:s.buffColor,
        endsAtMs: at + Math.min(7.2 + i * 9, s.ccId ? 60 : s.duration) * 1000,
    }));
    const buff = c.coverage === "auto" ? [...buffs].sort((a,b) => a.endsAtMs - b.endsAtMs)[0] :
        buffs.find(b => String(b.id) === c.coverage);
    const attacks = timelineGroups(c.plan.filter(s => s.type !== "buff" && !s.reserve))
        .sort((a,b) => a[0].priority - b[0].priority).flat();
    const count = Math.min(c.count, attacks.length);
    const skip = demo === "hold" ? Math.max(0, Math.min(2, attacks.length - 1)) : 0;
    const held = timelinePriorities(attacks.splice(0, skip)).map((s,i) => ({ position:c.plan.indexOf(s)+1, id:s.id, name:s.name, key:s.key, sinceMs:at - 2400 + i * 1300 }));
    const reserves = c.plan.filter(s => s.reserve).map((s, i) => ({ id: s.id, key: s.key, name: s.name,
        energy: timelineChargeKind(s.id) ? 65 : undefined,
        readyAtMs: demo === "reserve" && s.id !== HOLY_ENERGY_SKILL_ID ? at + 1500 + 700 * i : 0 }));
    const slots: TimelineSlot[] = [];
    const shared = new Map<number,number>();
    const reused = new Set(attacks.map(s=>s.id)).size !== attacks.length;
    for (const group of timelineGroups(attacks)) {
        const cycle = Math.max(group.reduce((n,s) => n + s.repeat, 0) * c.beat, ...group.map(s => s.cd));
        const base = slots.length;
        const deadlines = group.map((s, i) => {
            const index = base + i;
            const cd = s.id === DARK_ENERGY_SKILL_ID ? Math.min(12, s.cd) : index < 4 ? 0 : Math.min(s.cd, index === 4 ? 3.2 : index === 5 ? 4.8 : 32.5);
            if (!shared.has(s.id)) shared.set(s.id, cd ? at + cd * 1000 : 0);
            return shared.get(s.id)!;
        });
        group.forEach((s, i) => slots.push({ ...s, position:c.plan.indexOf(s)+1, group:c.plan.indexOf(group[0])+1, groupRepeat: group[0].groupRepeat,
            energy: timelineChargeKind(s.id) ? 65 : undefined,
            round: 1, pass: 1, casts: 0, cycle, readyAtMs: deadlines[i], groupReadyMs: deadlines[i] }));
    }
    if (!reused) slots.sort((a,b) => Number(timelineWaitingForCharge(a)) - Number(timelineWaitingForCharge(b)) || a.readyAtMs - b.readyAtMs);
    return { count, labels: c.labels, queueLabels: c.queueLabels, direction: c.direction, beat: c.beat, x: c.x, y: c.y, locked: false,
        slots: slots.slice(0, count), buffs, buff, held, reserves,
        result: result ? { hits: 25, total: 26, peak: 18, endsAtMs: at + 3200 } : undefined };
}
