import { eventIdCharacterConditionDisable, eventIdEntityDisappear, eventIdSkillState,
    type eventBase, type eventCharacterConditionDisable, type eventDamage, type eventSkillState } from "./protocols";

export const AWAKENING_MS = 10_000;
export type AwakeningState = { startMs: number; held: boolean };

// Some observations contain the recipient's burst-effect signal without
// CC516. Keep this separate from the condition map and from skill casts.
export class AwakeningTracker {
    readonly states = new Map<string, AwakeningState>();

    observe(event: eventBase) {
        if (event.EventId === eventIdSkillState) {
            const state = event as eventSkillState;
            if (state.SkillId !== 58014 || state.Scope !== "burst-effect") return;
            const current = this.states.get(state.Id);
            if (!state.Active) {
                // Releasing the held skill does not cancel the ten-second effect.
                if (current) current.held = false;
            } else if (!current?.held) {
                this.states.set(state.Id, { startMs: state.AtMs || state.At * 1000, held: true });
            }
        } else if (event.EventId === eventIdEntityDisappear ||
            (event.EventId === eventIdCharacterConditionDisable && (event as eventCharacterConditionDisable).CCId === 516)) {
            this.states.delete(event.Id);
        }
    }

    annotate(hit: eventDamage): eventDamage {
        const current = this.states.get(hit.Id);
        if (!current) return hit;
        const elapsed = (hit.AtMs || hit.At * 1000) - current.startMs;
        return elapsed >= 0 && elapsed < AWAKENING_MS ? { ...hit, AwakeningAtMs: current.startMs } : hit;
    }
}
