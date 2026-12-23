import type { EffectTimerOverlayItem, FestivalFoodSettings } from "./effectTimer";

export const foodStages = [
    { name: "吃撑了", left: 0, right: 450, color: "#a1e9ac" },
    { name: "还行", left: 450, right: 868, color: "#bbe4fc" },
    { name: "有点饿", left: 868, right: 1295, color: "#ffe18e" },
    { name: "饥饿", left: 1295, right: 1697, color: "#ffb875" },
    { name: "快饿死了", left: 1697, right: 2172, color: "#ff9985" },
] as const;

export function foodThresholds(minutes: number): number[] {
    const total = minutes * 60;
    // Long meals stay full until the last half hour.
    return minutes > 30 ? [total, 1800, 1200, 600, 60] : [total, total * .75, total * .5, total * .25, 60];
}

export function foodStage(seconds: number, totalSeconds: number): number {
    if (seconds > 1800) return 0;
    const thresholds = foodThresholds(totalSeconds / 60);
    for (let i = thresholds.length - 1; i >= 1; i--) {
        if (seconds <= thresholds[i]) return i;
    }
    return 0;
}

export function foodClock(seconds: number): string {
    const left = Math.max(0, Math.ceil(seconds));
    const mm = Math.floor((left % 3600) / 60);
    const hh = Math.floor(left / 3600);
    const prefix = hh ? hh + ":" + String(mm).padStart(2, "0") : String(mm);
    return prefix + ":" + String(left % 60).padStart(2, "0");
}

export interface FoodSignal {
    Kind: "applied" | "expiring" | "removed" | "revised";
    StartedMs?: number;
    DurationSeconds?: number;
    BaseSeconds?: number;
    Estimated?: boolean;
    SelfPlaced?: boolean;
    SecondBiteHint?: boolean;
    AtMs: number;
}

// Live desktop calculation runs in Go. Standalone uses the last normalized
// notice, never placement, chat text or the previous meal's tier.
export function foodTimer(config: FestivalFoodSettings, signal: FoodSignal | undefined, now: number): EffectTimerOverlayItem | undefined {
    if (!config.enabled || !signal || signal.Kind === "removed" || !(signal.AtMs > 0)) return;
    const startedAtMs = signal.Kind === "revised" ? signal.StartedMs : signal.AtMs;
    if (!startedAtMs || startedAtMs > signal.AtMs) return;
    const estimated = !config.manual && signal.Kind !== "expiring" && (signal.Estimated === true || !signal.DurationSeconds);
    const base = signal.BaseSeconds || 1800;
    const echoHintSeconds = estimated ? config.echoSeconds : 0;
    const durationSeconds = config.manual ? config.minutes * 60 : estimated ? base : signal.DurationSeconds || base;
    const secondBiteHint = estimated && !signal.SelfPlaced && !!signal.SecondBiteHint;
    const endsAtMs = startedAtMs + (signal.Kind === "expiring" ? 60 : durationSeconds) * 1000;
    if (endsAtMs <= now) return;
    return {
        key: "festival-food", sourceType: "festival-food", sourceId: 0, name: "庆典料理", enabled: true,
        orientation: "horizontal", durationSeconds, startedAtMs, endsAtMs, estimated, secondBiteHint, echoHintSeconds, generation: startedAtMs,
        targetMode: "self", targetId: "", alwaysVisible: false, iconUrl: "",
        x: config.x, y: config.y, scalePercent: config.scalePercent, opacityPercent: 100,
    };
}

export interface FoodCallout {
    bite: boolean;
    // Zero denotes an unknown bonus with no user hint. Undefined hides the line.
    echo?: number;
}

// Keep the countdown at the original anchor when the short callout disappears.
export function foodCallout(item: EffectTimerOverlayItem, now: number): FoodCallout | undefined {
    const elapsed = now - item.startedAtMs;
    if (elapsed < 0 || elapsed >= 10000 || item.endsAtMs <= now) return;
    const bite = !!item.secondBiteHint;
    if (elapsed < 5000 && item.estimated) return { bite, echo: item.echoHintSeconds || 0 };
    if (bite) return { bite };
}

export function foodPreviewSeconds(config: FestivalFoodSettings): number {
    return config.manual ? config.minutes * 60 : 1800;
}

export function foodPreview(config: FestivalFoodSettings, index: number, now: number): EffectTimerOverlayItem {
    const total = foodPreviewSeconds(config);
    const remaining = foodThresholds(total / 60)[index] ?? total;
    const start = now - (total - remaining) * 1000;
    const first = index === -2 && !config.manual;
    const item = foodTimer({ ...config, enabled: true }, {
        Kind: "applied", AtMs: start, DurationSeconds: first ? 1800 : total,
        Estimated: first, SecondBiteHint: first,
    }, now)!;
    const cycle = index === -1;
    return { ...item, generation: now, targetId: cycle ? "preview-cycle" : "preview",
        previewExpiresAtMs: now + (cycle ? FOOD_CYCLE_MS : first ? 7000 : 4000) };
}

const FOOD_CYCLE_MS = 7500;
export function foodRemaining(item: EffectTimerOverlayItem, now: number): number {
    if (item.targetId === "preview-cycle" && item.previewExpiresAtMs) {
        const elapsed = Math.max(0, FOOD_CYCLE_MS - (item.previewExpiresAtMs - now));
        const samples = foodThresholds(item.durationSeconds / 60);
        const i = Math.min(4, Math.floor(elapsed / 1500));
        return samples[i] - (elapsed % 1500) / 1000;
    }
    return (item.endsAtMs - now) / 1000;
}
