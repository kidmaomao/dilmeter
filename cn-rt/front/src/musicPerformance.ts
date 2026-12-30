import { battleScoreWindows } from "./scoreTiming";
export { scoreDurationMs } from "./scoreTiming";
import { eventIdLocalEntity, type eventBase, type eventCharacterConditionEnable } from "./protocols";
import { resolveBuffExpiresAt } from "./buffAlert";

// A performance is evidence of the caster's value, separate from the
// recipient's currently active Buff. Switching songs must not erase it.
export const eventIdMusicPerformance = 23;
export type ScoreEffect = {
    Name: string; MaxAttackPercent: number; MinAttackPercent?: number;
    RefreshAtMs?: number[];
    EndedAtMs?: number;
};

type ScorePulse = { atMs: number; recipients: string[] };
export type MusicPerformance = Omit<eventCharacterConditionEnable, "EventId"> & {
    EndedAt?: number; Score?: ScoreEffect; ScorePulses?: ScorePulse[]; ScoreCastAtMs?: number;
};
export const musicConditionIds = [680, 192, 193];

export type ScoreApplication = ScoreEffect & { atMs: number };

export function personalScoreApplications(performances: MusicPerformance[], localId: string): ScoreApplication[] {
    // Raw logs also contain preparations made before the first hit. Battle
    // exports already contain only notices from their saved time range.
    return performances.flatMap(({ Score, Id, At, AtMs }) =>
        Score && Id === localId ? [{ ...Score, atMs: AtMs || At * 1000 }] : [],
    ).sort((a, b) => b.atMs - a.atMs);
}

// A performance alone has no boss or damage. Reuse the NDJSON reader and
// include only the application data, with a file-local recipient identifier.
export function scoreHistoryNdjson(newestFirst: ScoreApplication[]): string {
    if (!newestFirst.length) return "";
    const rows = newestFirst.slice().reverse().map(({ atMs, Name, MaxAttackPercent, MinAttackPercent, RefreshAtMs, EndedAtMs }) => ({
        EventId: eventIdMusicPerformance, Id: "self", At: Math.floor(atMs / 1000), AtMs: atMs,
        Score: { Name, MaxAttackPercent, MinAttackPercent, RefreshAtMs, EndedAtMs },
    }));
    const local = { EventId: eventIdLocalEntity, Id: "self", At: rows[0].At, Reliable: true };
    return [local, ...rows].map(row => JSON.stringify(row)).join("\n") + "\n";
}

function recipientsAt(atMs: number, ids?: string[]): ScorePulse[] {
    if (!Array.isArray(ids)) return [];
    const recipients = [...new Set(ids.filter(id => typeof id === "string" && id && id !== "0"))];
    return recipients.length ? [{ atMs, recipients }] : [];
}

export function recordMusicPerformance(event: eventBase, performances: MusicPerformance[]) {
    if (event.EventId !== 4 && event.EventId !== eventIdMusicPerformance) return;
    const condition = event as eventBase & MusicPerformance & { ScoreRefreshForMs?: number; ScoreEndForMs?: number; ScoreRecipients?: string[] };
    const anchor = condition.ScoreEndForMs || condition.ScoreRefreshForMs;
    if (event.EventId === eventIdMusicPerformance && anchor) {
        // A refresh extends a confirmed application. A stop only removes the
        // playing prop, so it cannot supply the end of a received effect.
        const atMs = condition.AtMs || event.At * 1000;
        if (atMs <= anchor) return;
        for (let i = performances.length - 1; i >= 0; i--) {
            const row = performances[i];
            if (row.Id !== event.Id || row.AtMs !== anchor || !row.Score) continue;
            if (row.Score.EndedAtMs || atMs <= (row.Score.RefreshAtMs?.at(-1) ?? anchor)) return;
            const update = condition.ScoreEndForMs ? { EndedAtMs: atMs } : { RefreshAtMs: [...(row.Score.RefreshAtMs ?? []), atMs] };
            const pulses = condition.ScoreRefreshForMs ? recipientsAt(atMs, condition.ScoreRecipients) : [];
            const next = { ...row, Score: { ...row.Score, ...update } };
            if (pulses.length) next.ScorePulses = [...(row.ScorePulses ?? []), ...pulses];
            performances[i] = next;
            return;
        }
        return;
    }
    if (event.EventId === eventIdMusicPerformance && (condition.Score || condition.ScoreCastAtMs)) {
        const { Score, Id, At, AtMs } = condition;
        const atMs = AtMs || At * 1000;
        const row: MusicPerformance = { Id, At, AtMs, CCId: 0, AttackerId: condition.AttackerId || "", DisableAt: 0 };
        const cast = condition.ScoreCastAtMs;
        if (cast && Number.isSafeInteger(cast) && cast > 0 && cast <= atMs) row.ScoreCastAtMs = cast;
        const pulses = recipientsAt(atMs, condition.ScoreRecipients);
        if (pulses.length) row.ScorePulses = pulses;
        if (!Score) {
            // The recorder was not a recipient. Never invent a personal
            // application, a percentage, or an implicit target for the caster.
            if (row.ScoreCastAtMs && Id && Id !== "0" && Id === row.AttackerId && pulses.length) performances.push(row);
            return;
        }
        if (typeof Score.Name !== "string" || !Score.Name || !Number.isFinite(Score.MaxAttackPercent) || Score.MaxAttackPercent <= 0) return;
        const verified: ScoreEffect = { Name: Score.Name, MaxAttackPercent: Score.MaxAttackPercent };
        if (Score.MinAttackPercent && Number.isFinite(Score.MinAttackPercent)) verified.MinAttackPercent = Score.MinAttackPercent;
        let last = AtMs || At * 1000;
        if (Array.isArray(Score.RefreshAtMs)) for (const ms of Score.RefreshAtMs) {
            if (Number.isSafeInteger(ms) && ms > last) {
                (verified.RefreshAtMs ??= []).push(ms);
                last = ms;
            }
        }
        if (Score.EndedAtMs && Number.isSafeInteger(Score.EndedAtMs) && Score.EndedAtMs > last) verified.EndedAtMs = Score.EndedAtMs;
        row.Score = verified;
        performances.push(row);
        return;
    }
    if (!musicConditionIds.includes(condition.CCId) || !condition.AttackerId || condition.AttackerId === "0") return;
    const { EventId: _, Sequence: __, ...performance } = condition;
    performances.push(performance);
}

export function endMusicPerformances(performances: MusicPerformance[], at: number, actorId?: string) {
    for (const performance of performances) {
        if (performance.At > at || (actorId && performance.Id !== actorId && performance.AttackerId !== actorId)) continue;
        // Losing sight of the performer does not remove the received attack bonus.
        if (actorId && performance.ScoreCastAtMs && !performance.Score) continue;
        if (actorId && performance.Score && performance.Id !== actorId) continue;
        performance.EndedAt = Math.min(performance.EndedAt ?? Infinity, at);
    }
}

export function musicPerformanceExpiry(performance: MusicPerformance): number | null {
    if (performance.Score || performance.ScoreCastAtMs) return null;
    const expiry = resolveBuffExpiresAt(performance);
    return performance.EndedAt === undefined ? expiry : Math.min(expiry ?? Infinity, performance.EndedAt);
}

export function musicPerformanceInSession(performance: MusicPerformance, start: number, end: number): boolean {
    if (performance.At > end) return false;
    if (performance.At >= start) return true;
    if (performance.Score || performance.ScoreCastAtMs) return battleScoreWindows([performance]).some(window => window.end > start);
    const expiry = musicPerformanceExpiry(performance);
    // Only carry a preparatory performance while its recorded duration still
    // reaches this fight; unknown-duration and expired older casts stay out.
    return expiry !== null && expiry > start;
}
