import type { BuffStackAlertOverlayItem, SkillCooldownRule } from "./skillCooldown";

export const DORCHA_MASTERY_SKILL_ID = 27000;
export const DORCHA_STAT_ID = 196;
export const DORCHA_MAXIMUM = 15;
export const DEFAULT_DORCHA_THRESHOLD = 5;
const SOUND_THRESHOLD = 3;

export function normalizeDorchaThreshold(value: unknown, fallback = DEFAULT_DORCHA_THRESHOLD): number {
    const n = Number(value);
    return Number.isFinite(n) && n >= 1 && n <= 15 ? Math.round(n) : fallback;
}

function seconds(value: unknown, fallback: number) {
    if (value == null || value === "" || !Number.isFinite(Number(value))) return fallback;
    return Math.round(Math.max(0, Math.min(86400, Number(value))) * 10) / 10;
}

// Old profiles used 3 for both. Upgrade the shared default only once.
// Keep custom popup thresholds and avoid raising a lower sound threshold.
export function dorchaRuleFields(skillId: number, raw: Partial<SkillCooldownRule> = {}) {
    if (skillId !== DORCHA_MASTERY_SKILL_ID) return { quantityThreshold: normalizeDorchaThreshold(raw.quantityThreshold, 3) };
    const legacy = !raw.quantitySoundThreshold && raw.quantitySoundDelaySeconds == null && raw.quantitySoundCooldownSeconds == null;
    const threshold = legacy && Number(raw.quantityThreshold) === 3 ? DEFAULT_DORCHA_THRESHOLD : normalizeDorchaThreshold(raw.quantityThreshold);
    return {
        quantityThreshold: threshold,
        quantitySoundThreshold: normalizeDorchaThreshold(raw.quantitySoundThreshold, legacy ? Math.min(SOUND_THRESHOLD, threshold) : SOUND_THRESHOLD),
        quantitySoundDelaySeconds: seconds(raw.quantitySoundDelaySeconds, .5),
        quantitySoundCooldownSeconds: seconds(raw.quantitySoundCooldownSeconds, 10),
    };
}

export function normalizeDorchaScalePercent(value: unknown): number {
    const n = Number(value);
    return Number.isFinite(n) && n > 0 ? Math.min(200, Math.max(50, Math.round(n))) : 100;
}

export function formatDorchaQuantity(value: number): string {
    // Truncate display precision so 2.999 cannot look like 3 while warning.
    return String(Math.floor(Math.min(15, Math.max(0, value)) * 100) / 100);
}

export interface DorchaQuantityRuntime {
    observed: boolean;
    quantity: number;
    below: boolean;
    threshold: number;
    triggeredAtMs: number;
    generation: number;
    soundDueAtMs?: number;
    lastSoundAtMs?: number;
}

export function initialDorchaQuantityRuntime(): DorchaQuantityRuntime {
    return { observed: false, quantity: 0, below: false, threshold: DEFAULT_DORCHA_THRESHOLD, triggeredAtMs: 0, generation: 0 };
}

export function applyDorchaQuantityObservation(
    previous: DorchaQuantityRuntime, raw: unknown, rawThreshold: unknown, atMs: number, rule?: SkillCooldownRule,
): DorchaQuantityRuntime {
    const threshold = normalizeDorchaThreshold(rawThreshold);
    if (typeof raw !== "number" || !Number.isFinite(raw) || raw < 0 || raw > 15) {
        return { ...initialDorchaQuantityRuntime(), threshold, generation: previous.generation, lastSoundAtMs: previous.lastSoundAtMs };
    }
    const below = raw < threshold;
    const crossed = below && (!previous.observed || !previous.below);
    const changedSetting = previous.observed && threshold !== previous.threshold;
    const soundThreshold = normalizeDorchaThreshold(rule?.quantitySoundThreshold, SOUND_THRESHOLD);
    let { soundDueAtMs, lastSoundAtMs } = previous;
    if (!rule?.enabled || rule.barOnly || rule.soundMode === "none" || (rule.soundMode === "custom" && !rule.customSoundId) || raw >= soundThreshold) {
        soundDueAtMs = undefined;
    } else {
        // A crossing during cooldown is discarded, even if the quantity stays low.
        if ((!previous.observed || previous.quantity >= soundThreshold) &&
            (lastSoundAtMs == null || atMs - lastSoundAtMs >= Math.round(seconds(rule.quantitySoundCooldownSeconds, 10) * 1000))) {
            soundDueAtMs = atMs + Math.round(seconds(rule.quantitySoundDelaySeconds, .5) * 1000);
        }
        if (soundDueAtMs != null && atMs >= soundDueAtMs) {
            soundDueAtMs = undefined;
            lastSoundAtMs = atMs;
        }
    }
    return {
        observed: true, quantity: raw, below, threshold, soundDueAtMs, lastSoundAtMs,
        triggeredAtMs: crossed && !changedSetting ? atMs : previous.triggeredAtMs,
        generation: previous.generation + (crossed && !changedSetting ? 1 : 0),
    };
}

export function dorchaQuantityOverlayItem(
    state: DorchaQuantityRuntime, rule: SkillCooldownRule | undefined,
): BuffStackAlertOverlayItem | undefined {
    if (!rule?.enabled || rule.barOnly || (!rule.alwaysVisible && (!state.observed || !state.below))) return;
    return {
        ccId: 0, skillId: DORCHA_MASTERY_SKILL_ID,
        name: state.observed && state.below ? "多尔卡不足" : "多尔卡数量",
        stack: 0, quantityText: state.observed ? formatDorchaQuantity(state.quantity) : "--", quantityUnit: "/ 15",
        persistent: true, startedAtMs: state.triggeredAtMs, endsAtMs: 0, generation: state.generation,
        x: rule.x, y: rule.y, scalePercent: normalizeDorchaScalePercent(rule.scalePercent),
    };
}
