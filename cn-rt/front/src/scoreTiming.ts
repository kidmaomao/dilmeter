import type { MusicPerformance, ScoreApplication } from "./musicPerformance";

// Empirical estimates for the special battle score. Only an observed
// recipient pulse can renew the timer, and the removal notice takes priority.
export const SCORE_LEAD_MS = 10_000;
export const SCORE_DURATION_MS = 20_000;

export function isBattleScore(name: string) {
    return name === "战场的震慑" || name === "戰場的震懾";
}

export function scoreDurationMs(row: ScoreApplication): number | undefined {
    if (row.EndedAtMs && row.EndedAtMs > row.atMs) return row.EndedAtMs - row.atMs;
    if (!isBattleScore(row.Name)) return;
    return (row.RefreshAtMs?.at(-1) ?? row.atMs) + SCORE_DURATION_MS - row.atMs;
}

export type ScoreWindow = {
    sourceId: string; targetId: string; start: number; end: number;
    estimated: boolean; fromRoster: boolean;
};

// The local notice confirms one application. A listed teammate has only
// per-pulse evidence: their own last pulse sets their own estimated deadline.
export function battleScoreWindows(performances: readonly MusicPerformance[]): ScoreWindow[] {
    const result: ScoreWindow[] = [];
    for (const row of performances) {
        if (!row.Score || !isBattleScore(row.Score.Name)) continue;
        const atMs = row.AtMs || row.At * 1000;
        const start = atMs / 1000;
        const sourceId = row.AttackerId && row.AttackerId !== "0" ? row.AttackerId : "";
        const limit = row.EndedAt ?? Infinity;
        const duration = scoreDurationMs({ ...row.Score, atMs });
        if (duration === undefined) continue;
        const end = Math.min(limit, (atMs + duration) / 1000);
        if (!(end > start)) continue;
        result.push({ sourceId, targetId: row.Id, start, end,
            estimated: !row.Score.EndedAtMs || limit < row.Score.EndedAtMs / 1000, fromRoster: false });
        const byTarget = new Map<string, ScoreWindow>();
        for (const pulse of row.ScorePulses ?? []) {
            const time = pulse.atMs / 1000;
            if (time < start || time >= limit) continue;
            for (const id of pulse.recipients) {
                if (!id || id === "0" || id === row.Id) continue;
                const current = byTarget.get(id);
                const deadline = Math.min(limit, (pulse.atMs + SCORE_DURATION_MS) / 1000);
                if (current && time <= current.end) {
                    current.end = Math.max(current.end, deadline);
                } else {
                    const window = { sourceId, targetId: id, start: time, end: deadline, estimated: true, fromRoster: true };
                    byTarget.set(id, window);
                    result.push(window);
                }
            }
        }
    }
    return result;
}
