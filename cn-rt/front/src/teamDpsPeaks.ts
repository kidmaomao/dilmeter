import { AWAKENING_MS } from './awakening';
import type { ScoreWindow } from './scoreTiming';
import type { TeamDpsPoint } from './teamDps';

export interface PeakCondition {
    CCId: number; At?: number; AtMs?: number; Snapshot?: boolean; DurationMs?: number; AttackerId?: string; DisableAt?: number; DisableAtMs?: number;
}
export interface PeakDamage {
    At: number; AtMs?: number; AwakeningAtMs?: number; Damage: number; SkillId?: number; Conditions?: readonly PeakCondition[]; TargetConditions?: readonly PeakCondition[];
}
export interface PeakPlayer { entityId: string; label: string; damages: readonly PeakDamage[] }
export interface PeakAction { Id: string; At: number; AtMs?: number; SkillId: number; IsFallback?: boolean }
export interface PeakActor { label: string; ownerId?: string; isLocal?: boolean; isTeamMember?: boolean }
export interface PeakContext {
    actions?: readonly PeakAction[];
    scoreWindows?: readonly ScoreWindow[];
    actors?: Readonly<Record<string, PeakActor>>;
    skillName?: (id: number) => string;
    conditionName?: (id: number) => string;
}
export interface PeakContribution {
    actorId: string; actorLabel: string; skillId: number; name: string; damage: number; hits: number; share: number; increase?: number;
}
export interface PeakEffect {
    key: string; name: string; source: string; sourceId: string; target: string;
    hits?: number; damage?: number; note?: string;
    evidence: 'condition' | 'action'; at: number; newlyApplied: boolean;
}
export interface DpsPeak {
    id: string; point: TeamDpsPoint; title: string; contributions: PeakContribution[];
    effects: PeakEffect[]; damage: number; previousDps?: number;
    scoreCoverage?: { players: number; hits: number; damage: number; estimated: boolean };
}

// Names and mappings are from the bundled CN resource and the existing
// server-confirmed technique-condition mappings. A condition is context, never
// a claimed damage multiplier. In particular 520 is the state of Force of Nature.
const SUPPORT_SKILLS: Readonly<Record<number, string>> = {
    58005: '时间扭曲', 58014: '万钧之力', 59005: '崩坏波动', 53101: '战争序曲',
};
const EFFECTS: Readonly<Record<number, { name: string; skillId?: number; transientOnly?: boolean }>> = {
    487: { name: '时间扭曲', skillId: 58005 },
    516: { name: '万钧之力（觉醒）', skillId: 58014 },
    520: { name: '万钧之力（强健的状态）', skillId: 58014 },
    803: { name: '崩坏波动', skillId: 59005 },
    680: { name: '战争序曲', skillId: 53101 },
    321: { name: '无限连击' }, 322: { name: '无限连击最大化' },
    500: { name: '连击发动几率增加' }, 508: { name: '连击发动几率增加' }, 1087: { name: '连击伤害增加' },
    63: { name: '攻击力增加', transientOnly: true }, 388: { name: '最大伤害增加', transientOnly: true },
    392: { name: '闪电风暴' }, 426: { name: '死亡锁定' }, 504: { name: '防御削弱' },
    598: { name: '卡丁车水炸弹' }, 913: { name: '喵咪的奔袭' }, 1004: { name: '锐利之眼' },
    1093: { name: '最大保护减少' }, 1094: { name: '最大魔法保护减少' }, 1138: { name: '三叶草印记' },
    1164: { name: '防御／保护减少' }, 1165: { name: '魔法防御／魔法保护减少' }, 1166: { name: '增加受到的伤害' },
    1225: { name: '超燃咚咚' },
};

function sourceLabel(id: string, actors: PeakContext['actors']): string {
    const actor = actors?.[id];
    if (!id || id === '0' || !actor) return '来源未记录';
    if (actor.isLocal) return '自己';
    if (actor.ownerId) {
        const owner = actors?.[actor.ownerId];
        if (owner?.isLocal) return '自己的召唤物';
        if (owner?.isTeamMember) return `队友 ${owner.label} 的召唤物`;
    }
    return actor.isTeamMember ? `队友 ${actor.label}` : `其他角色 ${actor.label}`;
}
function conditionActive(c: PeakCondition, at: number) {
    const expires = c.DisableAtMs ? c.DisableAtMs / 1000 : c.DisableAt;
    return (!c.At || c.At <= at) && (!expires || expires > at);
}
function inWindow(at: number, from: number, to: number, includesStart: boolean) {
    return at <= to && (includesStart ? at >= from : at > from);
}
function prominentEffect(effect: PeakEffect) {
    return /^(487|516|520|803|score):/.test(effect.key) || /^action:.*:(58005|58014|59005)$/.test(effect.key);
}

// Match the native reminder's ten-second upper bound. An appearance
// snapshot without an expiry cannot start another ten seconds.
function awakeningAt(hit: PeakDamage, ms: number) {
    const c = hit.Conditions?.find(item => item.CCId === 516);
    const signal = hit.AwakeningAtMs;
    const expiry = c?.DisableAtMs || (c?.DisableAt || 0) * 1000;
    let start = signal;
    if (c && (!c.Snapshot || expiry)) {
        const observed = c.AtMs || (c.At === undefined ? undefined : c.At * 1000);
        const applied = !c.Snapshot && expiry && c.DurationMs && c.DurationMs <= AWAKENING_MS
            ? expiry - c.DurationMs : observed;
        if (applied !== undefined && (signal === undefined || applied > signal + 1000)) start = applied;
        const end = expiry || (start !== undefined && c.DurationMs && c.DurationMs > 0 ? start + c.DurationMs : 0);
        if (end && ms >= end && (signal === undefined || end > signal)) return;
    }
    if (start === undefined || ms < start || ms >= start + AWAKENING_MS) return;
    return { start: start / 1000, sourceId: c?.AttackerId && c.AttackerId !== '0' ? c.AttackerId : '' };
}

/** Inspect the exact same trailing window used by the plotted DPS point. */
export function explainDpsPeak(point: TeamDpsPoint, players: readonly PeakPlayer[], startAt: number, context: PeakContext = {}): DpsPeak {
    const from = startAt + point.custom.from, to = startAt + point.custom.to;
    const width = point.custom.to - point.custom.from;
    const previousFrom = Math.max(startAt, from - width);
    const contributions = new Map<string, PeakContribution>();
    const previous = new Map<string, number>();
    const effects = new Map<string, PeakEffect>();
    const scorePlayers = new Set<string>();
    let scoreHits = 0, scoreDamage = 0, scoreEstimated = false;
    const actions = (context.actions ?? []).filter(a => !a.IsFallback && SUPPORT_SKILLS[a.SkillId]);
    let damage = 0, previousDamage = 0;
    for (const player of players) {
        const scores = (context.scoreWindows ?? []).filter(item => item.targetId === player.entityId
            && item.end > from && item.start < to + 1).sort((a, b) => b.start - a.start);
        // Count damage dealt while covered, never an attributed damage increase.
        const coveredHit = (kind: 'score' | '516', sourceId: string, at: number, hit: PeakDamage, note?: string) => {
            const key = kind + ':' + sourceId + ':' + player.entityId;
            const prev = effects.get(key);
            effects.set(key, { key, name: kind === 'score' ? '战场的震慑' : EFFECTS[516].name,
                source: sourceLabel(sourceId, context.actors), sourceId, target: player.label, evidence: 'condition',
                at: Math.max(prev?.at ?? at, at), newlyApplied: !!prev?.newlyApplied || inWindow(at, from, to, point.custom.from === 0),
                hits: (prev?.hits ?? 0) + 1, damage: (prev?.damage ?? 0) + hit.Damage, note: note || prev?.note });
        };
        for (const hit of player.damages) {
            if (!Number.isFinite(hit.Damage) || hit.Damage <= 0 || !Number.isFinite(hit.At)) continue;
            const skillId = hit.SkillId || 0, key = `${player.entityId}:${skillId}`;
            if (from > startAt && inWindow(hit.At, previousFrom, from, previousFrom === startAt)) {
                previous.set(key, (previous.get(key) ?? 0) + hit.Damage); previousDamage += hit.Damage;
            }
            if (!inWindow(hit.At, from, to, point.custom.from === 0)) continue;
            damage += hit.Damage;
            const row = contributions.get(key) ?? { actorId: player.entityId, actorLabel: player.label, skillId,
                name: context.skillName?.(skillId) || (skillId === 58009 ? '连击' : `技能 ${skillId}`), damage: 0, hits: 0, share: 0 };
            row.damage += hit.Damage; row.hits++; contributions.set(key, row);
            const ms = hit.AtMs || hit.At * 1000;
            const score = scores.find(item => item.start <= ms / 1000 && ms / 1000 < item.end);
            if (score) {
                // Use the same single matching window as the per-player details.
                // Several sources can cover one player during the same peak.
                scorePlayers.add(player.entityId);
                scoreHits++;
                scoreDamage += hit.Damage;
                scoreEstimated ||= score.estimated || score.fromRoster;
                coveredHit('score', score.sourceId, score.start, hit,
                    score.fromRoster ? '按生效名单推算' : score.estimated ? '结束时间估算' : undefined);
            }
            const power = awakeningAt(hit, ms);
            if (power) {
                const selfUse = !power.sourceId && actions.some(a => a.Id === player.entityId && a.SkillId === 58014 && Math.abs(a.At - power.start) <= 1);
                coveredHit('516', power.sourceId || (selfUse ? player.entityId : ''), power.start, hit);
            }
            for (const [conditions, target] of [[hit.Conditions, player.label], [hit.TargetConditions, 'Boss']] as const) {
                for (const c of conditions ?? []) {
                    if (c.CCId === 516) continue; // recipient only, processed once above
                    const definition = EFFECTS[c.CCId];
                    if (!definition || !conditionActive(c, hit.At)) continue;
                    const newlyApplied = Number.isFinite(c.At) && inWindow(c.At!, from, to, point.custom.from === 0);
                    if (definition.transientOnly && !newlyApplied) continue;
                    // A missing attacker is only filled from the same actor's
                    // confirmed self-use at this condition's application time.
                    const selfUse = target !== 'Boss' && c.At && definition.skillId
                        ? actions.find(a => a.Id === player.entityId && a.SkillId === definition.skillId && Math.abs(a.At - c.At!) <= 1) : undefined;
                    const sourceId = c.AttackerId && c.AttackerId !== '0' ? c.AttackerId : selfUse?.Id ?? '';
                    const effectKey = `${c.CCId}:${sourceId}:${target}`;
                    const old = effects.get(effectKey);
                    effects.set(effectKey, { key: effectKey,
                        name: definition.skillId ? definition.name : context.conditionName?.(c.CCId) || definition.name,
                        source: sourceLabel(sourceId, context.actors), sourceId, target, evidence: 'condition',
                        at: Math.max(old?.at ?? 0, c.At ?? hit.At), newlyApplied: Boolean(old?.newlyApplied || newlyApplied) });
                }
            }
        }
    }
    for (const action of actions) {
        const at = action.AtMs && action.AtMs > 0 ? action.AtMs / 1000 : action.At;
        const actor = context.actors?.[action.Id];
        if (!actor || (!actor.isLocal && !actor.isTeamMember) || !inWindow(at, from, to, point.custom.from === 0)) continue;
        const covered = [...effects.values()].some(e => e.sourceId === action.Id &&
            Object.entries(EFFECTS).some(([ccId, definition]) => definition.skillId === action.SkillId && e.key.startsWith(`${ccId}:`)));
        if (covered) continue;
        const key = `action:${action.Id}:${action.SkillId}`;
        effects.set(key, { key, name: context.skillName?.(action.SkillId) || SUPPORT_SKILLS[action.SkillId],
            source: sourceLabel(action.Id, context.actors), sourceId: action.Id, target: '覆盖未确认', evidence: 'action', at, newlyApplied: true });
    }
    const rows = [...contributions.values()].sort((a,b) => b.damage-a.damage || a.skillId-b.skillId);
    for (const row of rows) {
        row.share = damage > 0 ? row.damage / damage : 0;
        if (from > startAt) row.increase = row.damage - (previous.get(`${row.actorId}:${row.skillId}`) ?? 0);
    }
    return { id: String(point.custom.elapsed), point, title: rows[0]?.name ?? '伤害峰值', contributions: rows, damage,
        scoreCoverage: scoreHits ? { players: scorePlayers.size, hits: scoreHits, damage: scoreDamage, estimated: scoreEstimated } : undefined,
        previousDps: from > startAt ? previousDamage / (from - previousFrom) : undefined,
        effects: [...effects.values()].sort((a,b) => Number(prominentEffect(b))-Number(prominentEffect(a)) || Number(b.newlyApplied)-Number(a.newlyApplied) || b.at-a.at || a.name.localeCompare(b.name)) };
}

/** Keep the strongest separated local maxima so annotations remain readable. */
export function selectDpsPeaks(points: readonly TeamDpsPoint[], windowSeconds = 5, limit = 6): TeamDpsPoint[] {
    const candidates: TeamDpsPoint[] = [];
    const maximum = Math.max(0, ...points.map(p => p.y));
    for (let i = 0; i < points.length; i++) {
        if (!(points[i].y > 0)) continue;
        let end = i;
        while (end + 1 < points.length && points[end + 1].y === points[i].y) end++;
        if (points[i].y > (points[i-1]?.y ?? 0) && points[i].y > (points[end+1]?.y ?? 0) && points[i].y >= maximum * .25) candidates.push(points[end]);
        i = end;
    }
    const chosen: TeamDpsPoint[] = [], separation = Math.max(10, windowSeconds * 2);
    for (const point of candidates.sort((a,b) => b.y-a.y || a.x-b.x)) {
        if (chosen.every(p => Math.abs(p.custom.elapsed-point.custom.elapsed) >= separation)) chosen.push(point);
        if (chosen.length >= limit) break;
    }
    return chosen.sort((a,b) => a.custom.elapsed-b.custom.elapsed);
}
