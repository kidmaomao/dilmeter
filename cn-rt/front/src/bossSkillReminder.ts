import catalog from './bossSkillCatalog';

export interface BossSkillDefinition { id: number; name: string; existingMechanic?: string }
export interface BossSkillGroup { key: string; dungeon: string; name: string; raceIds: number[]; skills: BossSkillDefinition[] }
export interface BossSkillRule {
    enabled: boolean;
    show: boolean;
    x: number;
    y: number;
    sound: { kind: string; soundId: string; name: string };
    /** Absolute seconds since this cast, not intervals between reminders. */
    delays: number[];
}
export const bossSkillCatalog: BossSkillGroup[] = catalog;
export const availableBossSkills = (boss: BossSkillGroup) => boss.skills.filter(skill => !skill.existingMechanic);
export const bossSkillKey = (boss: BossSkillGroup, skill: BossSkillDefinition) => `boss-skill:${boss.key}:${skill.id}`;
export function findBossSkill(key: string) {
    for (const boss of bossSkillCatalog) {
        const skill = boss.skills.find(skill => bossSkillKey(boss, skill) === key);
        if (skill) return { boss, skill };
    }
    return undefined;
}
export function createBossSkillRule(x = 850, y = 280): BossSkillRule {
    return { enabled: true, show: true, x, y, sound: { kind: 'electronic', soundId: '', name: '' }, delays: [0] };
}
function coordinate(value: unknown, fallback: number) {
    return typeof value === 'number' && Number.isFinite(value) ? Math.round(Math.max(-32000, Math.min(32000, value))) : fallback;
}
export function normalizeBossSkillRules(value: unknown): Record<string, BossSkillRule> {
    const result: Record<string, BossSkillRule> = {};
    if (!value || typeof value !== 'object' || Array.isArray(value)) return result;
    for (const [key, raw] of Object.entries(value)) {
        const definition = findBossSkill(key);
        if (!definition || definition.skill.existingMechanic || !raw || typeof raw !== 'object' || Array.isArray(raw)) continue;
        const delays: number[] = Array.isArray(raw.delays) ? raw.delays.slice(0, 8)
            .filter((d: unknown) => typeof d === 'number' && Number.isFinite(d) && d >= 0 && d <= 300)
            .map((d: number) => Math.round(d * 10) / 10) : [];
        result[key] = {
            enabled: raw.enabled === true, show: raw.show !== false,
            x: coordinate(raw.x, 850), y: coordinate(raw.y, 280),
            sound: { kind: ['none', 'electronic', 'skill-ready', 'custom'].includes(raw.sound?.kind) ? raw.sound.kind : 'none',
                soundId: typeof raw.sound?.soundId === 'string' ? raw.sound.soundId.slice(0, 128) : '',
                name: typeof raw.sound?.name === 'string' ? raw.sound.name.slice(0, 180) : '' },
            delays: delays.length ? [...new Set(delays)].sort((a,b) => a-b) : [0],
        };
    }
    return result;
}
