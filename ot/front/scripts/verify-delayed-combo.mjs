import assert from "node:assert/strict";
import { buildCustomConditionResult, buildPlayerSummary } from "../src/summaryCollector.ts";

const session = { startAt: 100, endAt: 120, totalDuration: 20, effectiveDuration: 20 };
const targets = new Set(["boss", "other"]);
const hit = (AtMs, SkillId, Damage, extra = {}) => ({
    Id: "A", TargetId: "boss", PetId: "", At: Math.floor(AtMs / 1000), AtMs,
    SkillId, Damage, IsDelayed: [58009, 58100, 58101].includes(SkillId), ...extra,
});
function check(hits, expected) {
    const player = { id: "A", equipItemMap: {}, applyDamages: hits };
    const report = buildPlayerSummary(player, "boss", session, targets);
    const combo = report.skillStats.find(s => s.skillId === hits.at(-1).SkillId);
    const damage = hits.at(-1).Damage;
    assert.equal(combo.totalHits, 1);
    assert.equal(combo.totalDamage, damage);
    assert.equal(report.totalDamage, hits.reduce((sum, h) => sum + h.Damage, 0));
    assert.deepEqual(combo.triggerSources.map(s => [s.skillId, s.count, s.damage]),
        expected === undefined ? [] : [[expected, 1, damage]]);
    assert.equal(combo.unmatchedTrigger?.damage, expected === undefined ? damage : undefined);
    const config = { filter: { type: "and", rules: [] }, groupBy: "none" };
    const result = buildCustomConditionResult(config, player, { id: "boss" }, session, targets);
    assert.equal(result.groups[0].skillSequence.at(-1).triggerSkillId, expected);
}

// Truncation puts the real ratio just below 2. A later tick may even fit the broad 2–2.3 range.
check([hit(100000, 59060, 1000.25), hit(101190, 59063, 910), hit(101250, 58009, 2000)], 59060);
check([hit(100000, 59063, 1000.25), hit(101190, 21002, 70), hit(101250, 58009, 2000)], 59063);
check([hit(100000, 59063, 150.5), hit(101250, 58009, 346)], 59063);
check([hit(100000, 21002, 20000016), hit(101200, 59063, 17), hit(101250, 58009, 40000030)], 21002);
// Never add ticks together, pick an arbitrary tied skill, or borrow a hit from another stream.
check([hit(100000, 59063, 60), hit(101000, 59063, 40), hit(101250, 58009, 200)], undefined);
check([hit(100000, 21002, 100), hit(100100, 59063, 100), hit(101250, 58009, 200)], undefined);
check([hit(100000, 21002, 100), hit(101000, 59063, 100), hit(101250, 58009, 200)], 21002);
check([hit(100000, 59063, 100), hit(101000, 59063, 100), hit(101250, 58009, 200)], 59063);
for (const extra of [{ TargetId: "other" }, { Id: "B" }, { PetId: "pet" }, { FromHealthDelta: true }]) {
    check([hit(100000, 59063, 100, extra), hit(101250, 58009, 200)], undefined);
}
check([hit(100000, 59063, 100), hit(103001, 58009, 200)], undefined);
// An intervening hit fits the old range, but only the earlier hit matches
// the integer reported by the server. Check both Stardust upgrades.
check([hit(100000, 59060, 1000.5), hit(100754, 59063, 1100), hit(100800, 58101, 480)], 59060);
check([hit(100000, 59060, 1000), hit(100790, 59063, 1050), hit(100800, 58101, 520)], 59060);
check([hit(100000, 59120, 1000), hit(101290, 54302, 1100), hit(101300, 58100, 540)], 59120);
check([hit(100000, 59063, 1000), hit(100600, 21002, 580), hit(101300, 58100, 585)], 59063);
check([hit(100000, 59063, 1000), hit(100800, 58101, 445)], undefined);
check([hit(100000, 59063, 1000), hit(101300, 58100, 999)], undefined);
check([hit(100000, 59060, 1000), hit(100100, 21002, 1000), hit(100800, 58101, 480)], undefined);
check([hit(100000, 59060, 1000), hit(100750, 21002, 1000), hit(100800, 58101, 480)], 59060);
check([hit(100000, 59060, 1000), hit(100800, 58101, 480)].map(({ AtMs, ...d }) => d), 59060);
check([hit(100000, 59060, 1000), hit(101300, 58100, 540, { FromHealthDelta: true })], undefined);
console.log("Delayed combo and Stardust attribution and damage totals verified.");
