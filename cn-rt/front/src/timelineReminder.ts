export type TimelineKind = "fixed" | "variable" | "buff";
export type TimelineDirection = "right" | "left" | "down" | "up";
export type TimelineDemo = "normal" | "hold" | "reserve";
export interface TimelineSkill {
    reserve?: boolean;
    id: number;
    name: string;
    key: string;
    type: TimelineKind;
    cd: number;
    priority: number;
    link: boolean;
    repeat: number;
    duration: number;
    lead: number;
    ccId?: number;
}

export interface TimelineSettings {
    direction: TimelineDirection;
    enabled: boolean;
    x: number;
    y: number;
    count: number;
    labels: boolean;
    beat: number;
    coverage: string;
    showResult: boolean;
    plan: TimelineSkill[];
}

interface TimelineSlot extends TimelineSkill {
    energy?: number;
    group: number;
    pass: number;
    casts: number;
    cycle: number;
    readyAtMs: number;
    groupReadyMs: number;
}

interface TimelineBuff {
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
    reserves?: { id: number; name: string; key: string; readyAtMs: number }[];
    held?: { id: number; name: string; key: string; sinceMs: number }[];
    buffs?: TimelineBuff[];
    x: number;
    y: number;
    count: number;
    labels: boolean;
    beat: number;
    locked: boolean;
    slots: TimelineSlot[];
    buff?: TimelineBuff;
    result?: { hits: number; total: number; peak: number; endsAtMs: number };
    previewExpiresAtMs?: number;
    feedback?: string;
    feedbackUntil?: number;
}

export const TIMELINE_LIMIT = 36;
export const TIMELINE_MAX_REPEAT = 99;

export function timelineSkill(id: number, name: string, key = "", cd = 0, priority = 3,
    type: TimelineKind = "fixed"): TimelineSkill {
    return { id, name: name.trim().slice(0, 12) || String(id), key, cd, priority, type,
        duration: 60, lead: 5, link: false, repeat: 1 };
}

export function defaultTimeline(): TimelineSettings {
    return {
        direction: "right", enabled: false, x: 600, y: 410, labels: true, count: 7, beat: 2, coverage: "auto", showResult: true,
        plan: [
            { ...timelineSkill(59041, "闪电链", "2", 17, 1), link: true },
            timelineSkill(59040, "龙炎", "3", 10, 1),
            timelineSkill(30102, "雷击", "1", 0, 3),
            timelineSkill(59047, "烬燃", "4", 36, 2),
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
        if (!row || !Number.isInteger(row.id) || row.id < 1 || row.id > 65535 ||
            plan.some(s => s.id === row.id)) return defaultTimeline();
        const key = String(row.key ?? "").trim().toUpperCase();
        const s = timelineSkill(row.id, String(row.name || row.id),
            /^[A-Z0-9]$/.test(key) && !plan.some(s => s.key === key) ? key : "");
        s.cd = bounded(row.cd, 0, 86400, 0);
        s.priority = Math.round(bounded(row.priority, 1, 3, 3));
        s.type = row.type === "variable" || row.type === "buff" ? row.type : "fixed";
        s.duration = bounded(row.duration, .1, 86400, 60);
        if (s.type === "buff" && row.ccId) s.ccId = Math.round(bounded(row.ccId, 0, 4294967295, 0));
        const leadMax = s.ccId ? 86400 : s.duration - .1;
        if (s.type !== "buff" && (row.reserve === true || row.id === (value as { reserveId?: number }).reserveId)) s.reserve = true;
        s.lead = Math.round(bounded(row.lead, 0, leadMax, Math.min(5, leadMax)) * 10) / 10;
        s.link = row.link === true;
        s.repeat = Math.round(bounded(row.repeat, 1, TIMELINE_MAX_REPEAT, 1));
        plan.push(s);
    }
    plan.forEach((s, i) => {
        if (s.type !== "buff" && !s.reserve) return;
        s.link = false;
        s.repeat = 1;
        if (i) plan[i - 1].link = false;
    });
    plan[plan.length - 1].link = false;
    const coverage = String(value.coverage ?? "auto");
    return {
        direction: value.direction === "up" || value.direction === "down" || value.direction === "left" ? value.direction : "right",
        enabled: value.enabled === true, x: Math.round(bounded(value.x, -32000, 32000, 600)),
        y: Math.round(bounded(value.y, -32000, 32000, 410)), count: Math.round(bounded(value.count, 3, 8, 7)),
        labels: value.labels !== false, showResult: value.showResult !== false,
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

export function moveTimelineGroup(plan: TimelineSkill[], id: number, delta: number) {
    const groups = timelineGroups(plan);
    const i = groups.findIndex(g => g.some(s => s.id === id));
    if (i < 0 || !groups[i + delta]) return plan;
    groups.splice(i + delta, 0, groups.splice(i, 1)[0]);
    return groups.flat();
}

export function timelineFan(frame: TimelineFrame) {
    const vertical = frame.direction === "down" || frame.direction === "up";
    const held = frame.held?.length ?? 0;
    const reserves = frame.reserves?.length ?? 0;
    const pitch = vertical ? 52 : 60;
    const stride = vertical ? 32 : 34;
    // Held attacks use the same pitch as current. Reserve cards overlap
    // the outermost held attack or, on their own, start with one full slot.
    const span = !held && reserves ? pitch + (reserves - 1) * stride : held * pitch + reserves * stride;
    return { vertical, held, reserves, pitch, stride, span };
}

export function timelineSize(frame: TimelineFrame, now: number) {
    // Match timelineFrame.dimensions in the native drag handler.
    const { vertical, span, pitch } = timelineFan(frame);
    const length = frame.slots.length * pitch + span;
    const remaining = frame.count - frame.slots.length;
    const dx = frame.direction === "left" ? remaining * pitch : vertical || !frame.count ? 0 : -span;
    const dy = frame.direction === "up" ? remaining * pitch : vertical && frame.count ? -span : 0;
    const x = frame.x + dx, y = frame.y + dy;
    let width = 0, height = 0;
    if (length) {
        width = vertical ? (frame.labels ? 160 : 64) : length + 12;
        height = vertical ? length + 8 : (frame.labels ? 82 : 64);
    }
    if (frame.buffs?.length) {
        width = Math.max(160, width);
        height += 22;
    }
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
        next = Math.max(next, (s.groupReadyMs - now) / 1000);
        times.push(next);
        next += frame.beat;
        if (slots[i + 1]?.group !== s.group) next += (s.repeat - s.pass) * s.cycle;
    }
    const last = times.filter(t => t < left).length - 1;
    const span = last < 0 ? 0 : Math.min(slots.length,
        last + .5 + (left - times[last]) / Math.max(.001, (times[last + 1] ?? next) - times[last]));
    return { left, span, covered: last + 1 };
}

// Both previews are built from an isolated copy. The skill order and display
// names reflect the editor even when the live reminder is switched off.
export function timelineSample(input: TimelineSettings, at: number, result = false, demo: TimelineDemo = "normal"): TimelineFrame {
    const c = normalizeTimeline(input);
    const buffs = c.plan.filter(s => s.type === "buff").map((s, i) => ({
        id: s.id, name: s.name, key: s.key, lead: s.lead, readyAtMs: 0,
        endsAtMs: at + Math.min(7.2 + i * 9, s.ccId ? 60 : s.duration) * 1000,
    }));
    const buff = c.coverage === "auto" ? [...buffs].sort((a,b) => a.endsAtMs - b.endsAtMs)[0] :
        buffs.find(b => String(b.id) === c.coverage);
    const attacks = c.plan.filter(s => s.type !== "buff" && !s.reserve);
    const count = Math.min(c.count, attacks.length);
    const skip = demo === "hold" ? Math.max(0, Math.min(2, attacks.length - 1)) : 0;
    const held = attacks.splice(0, skip).map((s,i) => ({ id:s.id, name:s.name, key:s.key, sinceMs:at - 2400 + i * 1300 }));
    const reserves = c.plan.filter(s => s.reserve).map((s, i) => ({ id: s.id, key: s.key, name: s.name,
        readyAtMs: demo === "reserve" ? at + 1500 + 700 * i : 0 }));
    const slots: TimelineSlot[] = [];
    for (const group of timelineGroups(attacks)) {
        const cycle = Math.max(group.length * c.beat, ...group.map(s => s.cd));
        const base = slots.length;
        const deadlines = group.map((s, i) => {
            const index = base + i;
            const cd = s.id === 59047 ? Math.min(12, s.cd) : index < 4 ? 0 : Math.min(s.cd, index === 4 ? 3.2 : index === 5 ? 4.8 : 32.5);
            return cd ? at + cd * 1000 : 0;
        });
        group.forEach((s, i) => slots.push({ ...s, group: group[0].id, repeat: group[0].repeat,
            pass: 1, casts: 0, cycle, readyAtMs: deadlines[i], groupReadyMs: Math.max(...deadlines) }));
    }
    return { count, labels: c.labels, direction: c.direction, beat: c.beat, x: c.x, y: c.y, locked: false,
        slots: slots.slice(0, count), buffs, buff, held, reserves,
        result: result ? { hits: 25, total: 26, peak: 18, endsAtMs: at + 3200 } : undefined };
}
