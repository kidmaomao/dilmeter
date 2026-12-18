import assert from "node:assert/strict";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { createServer } from "vite";

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const server = await createServer({ configFile: false, root, logLevel: "error",
    server: { middlewareMode: true, hmr: false, ws: false }, optimizeDeps: { noDiscovery: true, include: [] },
    resolve: { alias: { "@": path.join(root, "src") } } });
try {
    const { buildPlayerSummary, hasTriggerDetails } = await server.ssrLoadModule("/src/summaryCollector.ts");
    const hit = (AtMs, SkillId, Damage, extra = {}) => ({ AtMs, At: Math.floor(AtMs / 1000), Id: "A", TargetId: "boss", PetId: "", SkillId, Damage, ...extra });
    const session = { startAt: 100, endAt: 150, totalDuration: 50, effectiveDuration: 50 };
    const summary = (applyDamages) => buildPlayerSummary({ id: "A", applyDamages, equipItemMap: {} }, "boss", session, new Set(["boss", "other"]));
    const hits = [
        hit(99999, 59040, 100), // before fight
        hit(100000, 58009, 200),
        hit(101000, 59040, 100), hit(101001, 59041, 500),
        hit(101020, 58009, 210), hit(101030, 58009, 225), hit(101040, 58009, 1000),
        hit(101050, 58100, 50), hit(101060, 58101, 210), hit(101070, 58104, 50),
        hit(106000, 59042, 100, { TargetId: "other" }), hit(106010, 58101, 40),
        hit(110000, 59040, 100), hit(113001, 58100, 45),
        hit(120000, 59041, 500), hit(122999, 58101, 210),
        hit(130000, 59042, 100), hit(130030, 58009, 175),
        hit(140000, 59042, 100, { FromHealthDelta: true }), hit(140010, 58009, 220),
    ];
    const report = summary(hits);
    const skill = id => report.skillStats.find(s => s.skillId === id);
    const combo = skill(58009);
    assert.deepEqual(combo.triggerSources.map(s => [s.skillId, s.count, s.damage, s.minDamage, s.maxDamage]),
        [[59041, 1, 1000, 1000, 1000], [59040, 2, 435, 210, 225], [59042, 1, 175, 175, 175]]);
    assert.equal(combo.unmatchedTrigger.damage, 420);
    assert.equal(skill(58100).triggerSources[0].skillId, 59040);
    assert.equal(skill(58100).unmatchedTrigger.damage, 45);
    assert.deepEqual(skill(58101).triggerSources.map(s => [s.skillId, s.count, s.damage]), [[59041, 2, 420]]);
    assert.equal(skill(58101).unmatchedTrigger.damage, 40);
    assert.equal(hasTriggerDetails(58104), false);
    assert.equal(hasTriggerDetails(59040), false);
    assert.equal(report.totalDamage, hits.slice(1).reduce((s, d) => s + d.Damage, 0));
    for (const id of [58009, 58100, 58101]) {
        const row = skill(id), sources = [...row.triggerSources, row.unmatchedTrigger];
        assert.equal(hasTriggerDetails(id), true);
        assert.equal(sources.reduce((n, s) => n + s.count, 0), row.totalHits);
        assert.equal(sources.reduce((n, s) => n + s.damage, 0), row.totalDamage);
        assert.equal(Math.max(...sources.map(s => s.maxDamage)), row.maxNonCritDamage);
    }
    const legacy = summary([hit(101000, 59040, 100), hit(101001, 58101, 45)].map(({ AtMs, ...d }) => d));
    assert.equal(legacy.skillStats.find(s => s.skillId === 58101).triggerSources[0].skillId, 59040);
    console.log("Combo and Stardust source statistics verified, including unmatched hits, time bounds and separate targets.");
} finally { await server.close(); }
