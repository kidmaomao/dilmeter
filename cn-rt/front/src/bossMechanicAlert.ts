import { normalizeBossSkillRules, type BossSkillRule } from "./bossSkillReminder";

export type BossMechanicTrigger = "orb-spawn" | "skill-action" | "boss-spawn-cycle" | "mechanic-signal";
export type BossMechanicSoundMode = "none" | "dedicated" | "custom";

export interface BossMechanicAlertRule {
    key: string;
    name: string;
    bossRaceIds: number[];
    trigger: BossMechanicTrigger;
    skillId: number;
    triggerRaceIds: number[];
    /** Conditions emitted by a mechanism entity when it is consumed early. */
    cancelConditionIds: number[];
    enabled: boolean;
    /** Independently select Perlon's local-player and other-player targets. */
    tornadoMonitoring?: { self: boolean; teammates: boolean };
    scalePercent?: number;
    opacityPercent?: number;
    countdownSeconds: number;
    /** Lead time for a repeating green-curtain warning (1–62 seconds). */
    warningSeconds?: number;
    alwaysVisible?: boolean;
    persistentStyle?: 'timer' | 'bar';
    persistentX?: number;
    persistentY?: number;
    persistentScalePercent?: number;
    persistentOpacityPercent?: number;
    showCountdown: boolean;
    soundMode: BossMechanicSoundMode;
    customSoundId: string;
    customSoundName: string;
    /** Screen coordinate of this mechanic card's top-left corner. */
    x: number;
    y: number;
}

export interface BossMechanicAlertSettings {
    skillRules: Record<string, BossSkillRule>;
    perlonHealth: { enabled: boolean; x: number; y: number; scalePercent: number; opacityPercent: number };
    brontasRocks: { guidanceEnabled: boolean; enabled: boolean; x: number; y: number; scalePercent: number; rotation: number; facing: 'outward' | 'inward' | 'north' | 'south' };
    ancientGiantHealthEnabled: boolean;
    ancientGiantHealthX: number;
    ancientGiantHealthY: number;
    ancientGiantHealthScalePercent: number;
    ancientGiantHealthOpacityPercent: number;
    volume: number;
    x: number;
    y: number;
    scalePercent: number;
    /** Independently selectable phase bars for Miel's comfort-shard mechanic. */
    mielShardHealthPhases: MielShardHealthPhaseSettings;
    mielShardHealthBarX: number;
    mielShardHealthBarY: number;
    mielShardHealthBarScalePercent: number;
    mielShardHealthBarOpacityPercent: number;
    /** Legacy fields are read only while migrating settings saved by older builds. */
    miel60HealthBarEnabled?: boolean;
    miel60HealthBarX?: number;
    miel60HealthBarY?: number;
    miel60HealthBarScalePercent?: number;
    rules: Record<string, BossMechanicAlertRule>;
}

export interface MielShardHealthPhaseSettings {
    normal80: boolean;
    normal60: boolean;
    normal40: boolean;
    regret80: boolean;
}

export type MielShardHealthPhase = keyof MielShardHealthPhaseSettings;

export type MielOrbHealthPhase = "high" | "low" | "unknown";

/**
 * Pure red-orb resolution state.  Contact feedback can only provisionally
 * hide the warning at the Boss-variant checkpoint; the state remains alive so a
 * later server confirmation can make the warning visible again.
 */
export interface MielOrbRuntime {
    startedAtMs: number;
    endsAtMs: number;
    bossRaceId: number;
    healthPhase: MielOrbHealthPhase;
    requiredContacts: number;
    checkpointAtMs: number;
    contactCount: number;
    /** Contacts received no later than the checkpoint. */
    checkpointContactCount: number;
    lastContactAtMs: number | null;
    checkpointEvaluatedAtMs: number | null;
    provisionallyHidden: boolean;
    lateConfirmedAtMs: number | null;
}

export const MIEL_ORB_CONTACT_GROUP_MS = 120;
export const MIEL_ORB_HP_SPLIT_PERCENT = 60;
export const MIEL_ORB_LATE_CONFIRM_START_MS = 12_000;
export const MIEL_ORB_LATE_CONFIRM_END_MS = 14_750;

const MIEL_ORB_7603_REQUIRED_CONTACTS = 8;
const MIEL_ORB_7603_CHECKPOINT_MS = 8_000;
const MIEL_ORB_7615_REQUIRED_CONTACTS = 10;
const MIEL_ORB_7615_CHECKPOINT_MS = 11_000;

export const BOSS_MECHANIC_EVENT = "dilmeter-boss-mechanic-event";
const STORAGE_KEY = "dilmeter-cn-boss-mechanic-alert-v1";

function perlonRule(key: string, name: string, x: number): BossMechanicAlertRule {
    return { scalePercent: 100, opacityPercent: 100, ...(key === "perlon-tornado" ? { tornadoMonitoring: { self: false, teammates: false } } : {}), key, name, bossRaceIds: [193810], trigger: 'mechanic-signal', skillId: 0, triggerRaceIds: [], cancelConditionIds: [], enabled: false, countdownSeconds: 8, showCountdown: true, soundMode: 'dedicated', customSoundId: '', customSoundName: '', x, y: defaultOverlayY()+150 };
}
const DEFAULT_RULES: Record<string, BossMechanicAlertRule> = {
    'perlon-tornado': perlonRule('perlon-tornado', '佩隆 · 尔格龙卷风', defaultOverlayX()),
    'perlon-resonance': perlonRule('perlon-resonance', '佩隆 · 共鸣切换计时', defaultOverlayX()+140),
    "miel-green-curtain": {
        key: "miel-green-curtain",
        name: "四王绿幕",
        bossRaceIds: [7615],
        trigger: "boss-spawn-cycle",
        skillId: 0,
        triggerRaceIds: [],
        cancelConditionIds: [],
        enabled: false,
        countdownSeconds: 63,
        warningSeconds: 10, alwaysVisible: false, persistentStyle: "timer", persistentX: defaultOverlayX()+280, persistentY: defaultOverlayY()+140, persistentScalePercent: 100, persistentOpacityPercent: 100,
        showCountdown: true,
        soundMode: "dedicated",
        customSoundId: "",
        customSoundName: "",
        x: defaultOverlayX() + 280,
        y: defaultOverlayY(),
    },
    "miel-orb": {
        key: "miel-orb",
        name: "缠绕的神迹（环绕球）",
        bossRaceIds: [7603, 7615],
        trigger: "orb-spawn",
        skillId: 52402,
        triggerRaceIds: [7604, 7605, 7606, 7607, 7616, 7617, 7618, 7619],
        // CC 494 and the Boss's 52407 feedback show contact activity, but do
        // not authoritatively prove destruction.  The reference helper uses a
        // Boss-variant checkpoint, followed by a late-alive confirmation;
        // ordinary condition/entity disappearance must never cancel it.
        cancelConditionIds: [],
        enabled: false,
        countdownSeconds: 20,
        showCountdown: true,
        soundMode: "dedicated",
        customSoundId: "",
        customSoundName: "",
        x: defaultOverlayX(),
        y: defaultOverlayY(),
    },
    "miel-laser": {
        key: "miel-laser",
        name: "神剑（射线）",
        bossRaceIds: [7603, 7615],
        trigger: "skill-action",
        skillId: 52401,
        // The rotating beam is cast by the Boss-owned "安乐碎片" entities,
        // not necessarily by the 7603/7615 Boss entity itself.
        triggerRaceIds: [7604, 7605, 7606, 7607, 7608, 7616, 7617, 7618, 7619, 7620],
        cancelConditionIds: [],
        enabled: false,
        countdownSeconds: 5,
        showCountdown: true,
        soundMode: "dedicated",
        customSoundId: "",
        customSoundName: "",
        x: defaultOverlayX() + 140,
        y: defaultOverlayY(),
    },
};

export function loadBossMechanicAlertSettings(): BossMechanicAlertSettings {
    try {
        const parsed = JSON.parse(localStorage.getItem(STORAGE_KEY) || "null") as Partial<BossMechanicAlertSettings> | null;
        return normalizeBossMechanicAlertSettings(parsed);
    } catch {
        return normalizeBossMechanicAlertSettings(null);
    }
}

export function normalizeBossMechanicAlertSettings(value: unknown): BossMechanicAlertSettings {
    const fallback: BossMechanicAlertSettings = {
        skillRules: {},
        perlonHealth: normalizePerlonHealth(undefined),
        brontasRocks: { guidanceEnabled: false, enabled: false, x: 850, y: 450, scalePercent: 100, rotation: 0, facing: 'outward' },
        ancientGiantHealthEnabled: false, ancientGiantHealthX: 750, ancientGiantHealthY: 330, ancientGiantHealthScalePercent: 100, ancientGiantHealthOpacityPercent: 100,
        volume: 80,
        x: defaultOverlayX(),
        y: defaultOverlayY(),
        scalePercent: 100,
        mielShardHealthPhases: { normal80: false, normal60: true, normal40: false, regret80: false },
        mielShardHealthBarX: defaultOverlayX() - 100,
        mielShardHealthBarY: defaultOverlayY(),
        mielShardHealthBarScalePercent: 100,
        mielShardHealthBarOpacityPercent: 100,
        rules: cloneRules(DEFAULT_RULES),
    };
    if (!value || typeof value !== "object") return fallback;
    const parsed = value as Partial<BossMechanicAlertSettings>;
    const legacyX = clampInteger(parsed.x, -32000, 32000, fallback.x);
    const legacyY = clampInteger(parsed.y, -32000, 32000, fallback.y);
    const scalePercent = clampInteger(parsed.scalePercent, 50, 200, 100);
    const rules = cloneRules(DEFAULT_RULES);
    for (const key of ['perlon-tornado', 'perlon-resonance']) {
        const stored = parsed.rules?.[key];
        rules[key].scalePercent = clampInteger(stored?.scalePercent, 50, 200, scalePercent);
        rules[key].opacityPercent = clampInteger(stored?.opacityPercent, 20, 100, 100);
    }
    for (const [key, raw] of Object.entries(parsed.rules ?? {})) {
        if (!raw || typeof raw !== "object") continue;
        const base = rules[key];
        if (!base) continue;
        const storedRule = raw as Partial<BossMechanicAlertRule>;
        const storedCountdown = Number(storedRule.countdownSeconds);
        const countdownFallback = key === "miel-orb" && storedCountdown === 15
            ? 20
            : base.countdownSeconds;
        // Mechanic identity, Boss/fragment races and skill mapping always come
        // from the current build. Profiles preserve only user preferences so
        // an old profile cannot roll back newly supported Boss variants.
        rules[key] = {
            ...base,
            enabled: key === "perlon-tornado" && storedRule.tornadoMonitoring ? storedRule.tornadoMonitoring.self === true || storedRule.tornadoMonitoring.teammates === true : storedRule.enabled === true,
            ...(key === "perlon-tornado" ? { tornadoMonitoring: { self: storedRule.tornadoMonitoring ? storedRule.tornadoMonitoring.self === true : storedRule.enabled === true, teammates: storedRule.tornadoMonitoring ? storedRule.tornadoMonitoring.teammates === true : storedRule.enabled === true } } : {}),
            alwaysVisible: key === 'miel-green-curtain' && storedRule.alwaysVisible === true,
            persistentStyle: storedRule.persistentStyle === 'bar' ? 'bar' : 'timer',
            persistentX: clampInteger(storedRule.persistentX, -32000, 32000, legacyX+280),
            persistentY: clampInteger(storedRule.persistentY, -32000, 32000, legacyY+140),
            persistentScalePercent: clampInteger(storedRule.persistentScalePercent, 50, 200, 100),
            persistentOpacityPercent: clampInteger(storedRule.persistentOpacityPercent, 20, 100, 100),
            warningSeconds: key === "miel-green-curtain" ? clamp(storedRule.warningSeconds ?? 10, 1, 62, 10) : undefined,
            countdownSeconds: key === "miel-green-curtain" ? 63 : key === "miel-orb" && storedCountdown === 15
                ? 20
                : clamp(storedRule.countdownSeconds, 1, 120, countdownFallback),
            showCountdown: storedRule.showCountdown !== false,
            soundMode: sanitizeSoundMode(storedRule.soundMode),
            customSoundId: sanitizeText(storedRule.customSoundId, 128),
            customSoundName: sanitizeText(storedRule.customSoundName, 180),
            x: clampInteger(storedRule.x, -32000, 32000, key === "miel-green-curtain" ? legacyX + 280 : key === "miel-laser" ? legacyX + 140 : legacyX),
            y: clampInteger(storedRule.y, -32000, 32000, legacyY),
        };
    }
    const storedPhases = parsed.mielShardHealthPhases;
    const legacy60Enabled = parsed.miel60HealthBarEnabled !== false;
    return {
        skillRules: normalizeBossSkillRules(parsed.skillRules),
        perlonHealth: normalizePerlonHealth(parsed.perlonHealth),
        brontasRocks: normalizeBrontasRocks(parsed.brontasRocks),
        ancientGiantHealthEnabled: parsed.ancientGiantHealthEnabled === true,
        ancientGiantHealthX: clampInteger(parsed.ancientGiantHealthX, -32000, 32000, 750),
        ancientGiantHealthY: clampInteger(parsed.ancientGiantHealthY, -32000, 32000, 330),
        ancientGiantHealthScalePercent: clampInteger(parsed.ancientGiantHealthScalePercent, 50, 200, 100),
        ancientGiantHealthOpacityPercent: clampInteger(parsed.ancientGiantHealthOpacityPercent, 20, 100, 100),
        volume: clamp(parsed.volume, 0, 100, 80),
        x: legacyX,
        y: legacyY,
        scalePercent,
        mielShardHealthPhases: storedPhases && typeof storedPhases === "object"
            ? {
                normal80: storedPhases.normal80 === true,
                normal60: storedPhases.normal60 === true,
                normal40: storedPhases.normal40 === true,
                regret80: storedPhases.regret80 === true,
            }
            : { normal80: false, normal60: legacy60Enabled, normal40: false, regret80: false },
        mielShardHealthBarX: clampInteger(parsed.mielShardHealthBarX ?? parsed.miel60HealthBarX, -32000, 32000, fallback.mielShardHealthBarX),
        mielShardHealthBarY: clampInteger(parsed.mielShardHealthBarY ?? parsed.miel60HealthBarY, -32000, 32000, fallback.mielShardHealthBarY),
        mielShardHealthBarScalePercent: clampInteger(parsed.mielShardHealthBarScalePercent ?? parsed.miel60HealthBarScalePercent, 50, 200, 100),
        mielShardHealthBarOpacityPercent: clampInteger(parsed.mielShardHealthBarOpacityPercent, 20, 100, 100),
        rules,
    };
}

export function saveBossMechanicAlertSettings(settings: BossMechanicAlertSettings): void {
    settings.skillRules = normalizeBossSkillRules(settings.skillRules);
    settings.perlonHealth = normalizePerlonHealth(settings.perlonHealth);
    settings.brontasRocks = normalizeBrontasRocks(settings.brontasRocks);
    settings.ancientGiantHealthEnabled = settings.ancientGiantHealthEnabled === true;
    settings.ancientGiantHealthX = clampInteger(settings.ancientGiantHealthX, -32000, 32000, 750);
    settings.ancientGiantHealthY = clampInteger(settings.ancientGiantHealthY, -32000, 32000, 330);
    settings.ancientGiantHealthScalePercent = clampInteger(settings.ancientGiantHealthScalePercent, 50, 200, 100);
    settings.ancientGiantHealthOpacityPercent = clampInteger(settings.ancientGiantHealthOpacityPercent, 20, 100, 100);
    settings.volume = clamp(settings.volume, 0, 100, 80);
    settings.x = clampInteger(settings.x, -32000, 32000, defaultOverlayX());
    settings.y = clampInteger(settings.y, -32000, 32000, defaultOverlayY());
    settings.scalePercent = clampInteger(settings.scalePercent, 50, 200, 100);
    settings.mielShardHealthPhases = {
        normal80: settings.mielShardHealthPhases?.normal80 === true,
        normal60: settings.mielShardHealthPhases?.normal60 === true,
        normal40: settings.mielShardHealthPhases?.normal40 === true,
        regret80: settings.mielShardHealthPhases?.regret80 === true,
    };
    settings.mielShardHealthBarX = clampInteger(settings.mielShardHealthBarX, -32000, 32000, defaultOverlayX() - 100);
    settings.mielShardHealthBarY = clampInteger(settings.mielShardHealthBarY, -32000, 32000, defaultOverlayY());
    settings.mielShardHealthBarScalePercent = clampInteger(settings.mielShardHealthBarScalePercent, 50, 200, 100);
    settings.mielShardHealthBarOpacityPercent = clampInteger(settings.mielShardHealthBarOpacityPercent, 20, 100, 100);
    delete settings.miel60HealthBarEnabled;
    delete settings.miel60HealthBarX;
    delete settings.miel60HealthBarY;
    delete settings.miel60HealthBarScalePercent;
    for (const rule of Object.values(settings.rules)) {
        if (rule.key === 'perlon-tornado' || rule.key === 'perlon-resonance') {
            rule.scalePercent = clampInteger(rule.scalePercent, 50, 200, settings.scalePercent);
            rule.opacityPercent = clampInteger(rule.opacityPercent, 20, 100, 100);
        }
        rule.countdownSeconds = rule.key === "miel-green-curtain" ? 63 : clamp(rule.countdownSeconds, 1, 120, 5);
        if (rule.key === "miel-green-curtain") rule.warningSeconds = clamp(rule.warningSeconds ?? 10, 1, 62, 10);
        rule.alwaysVisible = rule.alwaysVisible === true;
        rule.persistentStyle = rule.persistentStyle === 'bar' ? 'bar' : 'timer';
        rule.persistentX = clampInteger(rule.persistentX, -32000, 32000, defaultOverlayX()+280);
        rule.persistentY = clampInteger(rule.persistentY, -32000, 32000, defaultOverlayY()+140);
        rule.persistentScalePercent = clampInteger(rule.persistentScalePercent, 50, 200, 100);
        rule.persistentOpacityPercent = clampInteger(rule.persistentOpacityPercent, 20, 100, 100);
        rule.soundMode = sanitizeSoundMode(rule.soundMode);
        rule.customSoundId = sanitizeText(rule.customSoundId, 128);
        rule.customSoundName = sanitizeText(rule.customSoundName, 180);
        rule.x = clampInteger(rule.x, -32000, 32000, defaultOverlayX());
        rule.y = clampInteger(rule.y, -32000, 32000, defaultOverlayY());
    }
    localStorage.setItem(STORAGE_KEY, JSON.stringify(settings));
}

export function resolveMielOrbHealthPhase(
    currentHealth: unknown,
    maximumHealth: unknown,
): MielOrbHealthPhase {
    const current = Number(currentHealth);
    const maximum = Number(maximumHealth);
    if (!Number.isFinite(current) || !Number.isFinite(maximum) || maximum <= 0 || current < 0) {
        return "unknown";
    }
    return current / maximum >= MIEL_ORB_HP_SPLIT_PERCENT / 100 ? "high" : "low";
}

export function createMielOrbRuntime(
    startedAtMs: number,
    bossRaceId: number,
    currentHealth?: unknown,
    maximumHealth?: unknown,
    countdownSeconds = 20,
): MielOrbRuntime {
    const start = finiteTimestamp(startedAtMs);
    const phase = resolveMielOrbHealthPhase(currentHealth, maximumHealth);
    const raceId = Number.isInteger(Number(bossRaceId)) ? Number(bossRaceId) : 0;
    // These two variants have different clear requirements even at the same
    // health percentage. Unknown variants use the conservative 10/+11 path.
    const eightContactVariant = raceId === 7603;
    const checkpointDelay = eightContactVariant ? MIEL_ORB_7603_CHECKPOINT_MS : MIEL_ORB_7615_CHECKPOINT_MS;
    const durationMs = Math.max(1_000, finiteNumber(countdownSeconds, 20) * 1000);
    return {
        startedAtMs: start,
        endsAtMs: start + durationMs,
        bossRaceId: raceId,
        healthPhase: phase,
        requiredContacts: eightContactVariant ? MIEL_ORB_7603_REQUIRED_CONTACTS : MIEL_ORB_7615_REQUIRED_CONTACTS,
        checkpointAtMs: start + checkpointDelay,
        contactCount: 0,
        checkpointContactCount: 0,
        lastContactAtMs: null,
        checkpointEvaluatedAtMs: null,
        provisionallyHidden: false,
        lateConfirmedAtMs: null,
    };
}

export function observeMielOrbContact(runtime: MielOrbRuntime, atMs: number): MielOrbRuntime {
    const observedAt = Number(atMs);
    if (!Number.isFinite(observedAt) || observedAt < runtime.startedAtMs || observedAt > runtime.endsAtMs) {
        return runtime;
    }
    if (runtime.lastContactAtMs !== null) {
        const elapsed = observedAt - runtime.lastContactAtMs;
        if (elapsed < MIEL_ORB_CONTACT_GROUP_MS) return runtime;
    }
    const contactCount = runtime.contactCount + 1;
    const crossedRequiredContacts = runtime.contactCount < runtime.requiredContacts
        && contactCount >= runtime.requiredContacts;
    return {
        ...runtime,
        contactCount,
        checkpointContactCount: runtime.checkpointContactCount + (observedAt <= runtime.checkpointAtMs ? 1 : 0),
        lastContactAtMs: observedAt,
        // The reference helper checks once at the scheduled checkpoint, but
        // also clears immediately if the required contact is reached later.
        provisionallyHidden: runtime.provisionallyHidden
            || (runtime.checkpointEvaluatedAtMs !== null && crossedRequiredContacts),
    };
}

/** Evaluate the scheduled Boss-variant checkpoint. */
export function advanceMielOrbRuntime(runtime: MielOrbRuntime, atMs: number): MielOrbRuntime {
    const observedAt = Number(atMs);
    if (!Number.isFinite(observedAt)
        || observedAt < runtime.checkpointAtMs
        || runtime.checkpointEvaluatedAtMs !== null) {
        return runtime;
    }
    return {
        ...runtime,
        checkpointEvaluatedAtMs: observedAt,
        provisionallyHidden: runtime.checkpointContactCount >= runtime.requiredContacts,
    };
}

/**
 * Record a 0x6d66 late confirmation only while the orb is unresolved. Once the
 * Boss-specific contact checkpoint has confirmed a clear, that decision is
 * terminal for this generation: a delayed/duplicate confirmation must not
 * resurrect the card at the 6.5-second warning threshold.
 */
export function observeMielOrbLateConfirmation(runtime: MielOrbRuntime, atMs: number): MielOrbRuntime {
    const observedAt = Number(atMs);
    if (!Number.isFinite(observedAt)) return runtime;
    const elapsed = observedAt - runtime.startedAtMs;
    if (elapsed < MIEL_ORB_LATE_CONFIRM_START_MS || elapsed > MIEL_ORB_LATE_CONFIRM_END_MS) {
        return runtime;
    }
    if (runtime.provisionallyHidden) return runtime;
    return {
        ...runtime,
        lateConfirmedAtMs: observedAt,
    };
}

export function isMielOrbVisible(runtime: MielOrbRuntime, atMs: number): boolean {
    const observedAt = Number(atMs);
    return Number.isFinite(observedAt)
        && observedAt >= runtime.startedAtMs
        && observedAt < runtime.endsAtMs
        && !runtime.provisionallyHidden;
}

function normalizePerlonHealth(raw: Partial<BossMechanicAlertSettings['perlonHealth']> | undefined): BossMechanicAlertSettings['perlonHealth'] {
    return { enabled: raw?.enabled === true, x: clampInteger(raw?.x, -32000, 32000, 750), y: clampInteger(raw?.y, -32000, 32000, 380), scalePercent: clampInteger(raw?.scalePercent, 50, 200, 100), opacityPercent: clampInteger(raw?.opacityPercent, 20, 100, 100) };
}

function defaultOverlayX(): number {
    if (typeof window === "undefined" || !window.screen) return 850;
    return Math.round(window.screen.width / 2 - 110);
}

function defaultOverlayY(): number {
    if (typeof window === "undefined" || !window.screen) return 280;
    return Math.round(window.screen.height * 0.27);
}

function sanitizeSoundMode(value: unknown): BossMechanicSoundMode {
    // Generic Boss sounds from older profiles migrate to the new mechanic-
    // specific timeline.  These two long cues are never exposed to Buff,
    // Debuff or skill-CD sound pickers.
    if (value === "dedicated" || value === "custom") return value;
    if (value === "electronic" || value === "voice") return "dedicated";
    return "none";
}

function sanitizeText(value: unknown, maxLength: number): string {
	if (typeof value !== "string") return "";
	return value.replace(/[\u0000-\u001f\u007f]/g, "").trim().slice(0, maxLength);
}

function clamp(value: unknown, min: number, max: number, fallback: number): number {
    const number = Number(value);
    return Number.isFinite(number) ? Math.min(max, Math.max(min, Math.round(number * 10) / 10)) : fallback;
}

function clampInteger(value: unknown, min: number, max: number, fallback: number): number {
    const number = Number(value);
    return Number.isFinite(number) ? Math.min(max, Math.max(min, Math.round(number))) : fallback;
}

function finiteTimestamp(value: unknown): number {
    const number = Number(value);
    return Number.isFinite(number) && number >= 0 ? number : 0;
}

function finiteNumber(value: unknown, fallback: number): number {
    const number = Number(value);
    return Number.isFinite(number) && number > 0 ? number : fallback;
}

function cloneRules(value: Record<string, BossMechanicAlertRule>): Record<string, BossMechanicAlertRule> {
    return JSON.parse(JSON.stringify(value)) as Record<string, BossMechanicAlertRule>;
}

function normalizeBrontasRocks(value?: Partial<BossMechanicAlertSettings['brontasRocks']>): BossMechanicAlertSettings['brontasRocks'] {
 return { guidanceEnabled: value?.guidanceEnabled === true, enabled: value?.enabled === true, x: clampInteger(value?.x,-32000,32000,850), y: clampInteger(value?.y,-32000,32000,450), scalePercent: clampInteger(value?.scalePercent,50,200,100), rotation: [0,90,180,270].includes(Number(value?.rotation)) ? Number(value?.rotation) : 0, facing: value?.facing === 'inward' || value?.facing === 'north' || value?.facing === 'south' ? value.facing : 'outward' };
}
