import type { MusicPerformance, ScoreApplication } from "./musicPerformance";

// Empirical estimates for the special battle score. Only an observed
// recipient pulse can renew the timer, and the removal notice takes priority.
export const SCORE_LEAD_MS = 10_000;
export const SCORE_DURATION_MS = 20_000;

export function isBattleScore(name: string) {
    // Saved records keep the server's title, independent of UI language.
    return name === "战场的震慑" || name === "戰場的震懾"
        || name === "戰場上的狂吼" || name === "戰場的狂吼";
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

// The cast timestamp groups pulses for the performer. Coverage starts only
// when a recipient is observed, never at the beginning of the performance.
function scoreInterval(row: MusicPerformance) {
    const sourceId = row.AttackerId && row.AttackerId !== "0" ? row.AttackerId : "";
    if (row.Score) {
        if (!isBattleScore(row.Score.Name)) return;
    } else if (!row.ScoreCastAtMs || !sourceId || row.Id !== sourceId || !row.ScorePulses?.length) return;
    const atMs = row.AtMs || row.At * 1000;
    const duration = row.Score ? scoreDurationMs({ ...row.Score, atMs }) : SCORE_DURATION_MS;
    if (duration === undefined) return;
    const start = atMs / 1000, limit = row.EndedAt ?? Infinity;
    const end = Math.min(limit, (atMs + duration) / 1000);
    if (!(end > start)) return;
    return { sourceId, start, end, castAtMs: row.ScoreCastAtMs ?? atMs,
        estimated: !row.Score?.EndedAtMs || limit < row.Score.EndedAtMs / 1000 };
}

export function battleScoreCasts(performances: readonly MusicPerformance[]) {
    return performances.flatMap(row => scoreInterval(row) ?? []);
}

// Keep a separate deadline per recipient. On a roster-only event row.Id
// identifies the performer and gives no evidence of personal coverage.
export function battleScoreWindows(performances: readonly MusicPerformance[]): ScoreWindow[] {
    const result: ScoreWindow[] = [];
    for (const row of performances) {
        const interval = scoreInterval(row);
        if (!interval) continue;
        const { sourceId, start, end, estimated } = interval;
        const limit = row.EndedAt ?? Infinity;
        if (row.Score) result.push({ sourceId, targetId: row.Id, start, end, estimated, fromRoster: false });
        const byTarget = new Map<string, ScoreWindow>();
        for (const pulse of row.ScorePulses ?? []) {
            const time = pulse.atMs / 1000;
            if (time < start || time >= limit) continue;
            for (const id of pulse.recipients) {
                if (!id || id === "0" || (row.Score && id === row.Id)) continue;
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
