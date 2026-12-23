import { strict as assert } from "node:assert";
import { readFile } from "node:fs/promises";
import { normalizeFestivalFood, normalizeEffectTimerSettings, endTransformationEffectTimers, type EffectTimerRuntime } from "../src/effectTimer.ts";

import { foodCallout, foodClock, foodPreview, foodRemaining, foodStage, foodThresholds, foodTimer } from "../src/festivalFood.ts";

const initialFood = normalizeEffectTimerSettings(null).festivalFood;
assert.deepEqual(initialFood, { enabled: false, manual: false, echoSeconds: 0, minutes: 30, x: 600, y: 260, scalePercent: 100 });
const food = normalizeEffectTimerSettings({
    rules: { "festival-food": { name: "collision" } },
    festivalFood: { enabled: true, minutes: 30, x: 120, y: -31, scalePercent: 300 },
});
assert.deepEqual(food.festivalFood, { enabled: true, manual: false, echoSeconds: 0, minutes: 30, x: 120, y: -31, scalePercent: 200 });
assert.deepEqual(food.rules, {});
const auto = food.festivalFood;
const shared = { Kind: "applied" as const, AtMs: 1000, DurationSeconds: 1200, BaseSeconds: 1200, Estimated: true };
assert.equal(foodTimer(auto, shared, 1000)?.estimated, true);
assert.equal(foodTimer({ ...auto, echoSeconds: 600 }, shared, 1000)?.durationSeconds, 1200);
assert.equal(foodTimer({ ...auto, echoSeconds: 600 }, { ...shared, Estimated: false }, 1000)?.durationSeconds, 1200);
assert.equal(foodTimer(auto, { ...shared, Estimated: false, DurationSeconds: 2400 }, 1000)?.durationSeconds, 2400);
assert.equal(foodTimer({ ...auto, manual: true, minutes: 40 }, shared, 1000)?.durationSeconds, 2400);
const revised = { ...shared, Kind: "revised" as const, AtMs: 1146000, StartedMs: 1000, DurationSeconds: 1800 };
assert.equal(foodTimer(auto, revised, 1146000)?.endsAtMs, 1201000);
assert.equal(foodTimer({ ...auto, echoSeconds: 600 }, revised, 1146000)?.endsAtMs, 1201000);
assert.equal(foodTimer({ ...auto, manual: true, minutes: 20 }, revised, 1146000)?.endsAtMs, 1201000);
const first = { Kind: "applied" as const, AtMs: 1000, DurationSeconds: 1800, Estimated: true, SecondBiteHint: true };
const withEcho = { ...auto, echoSeconds: 600 };
assert.equal(normalizeFestivalFood({ assumeEcho: true }).echoSeconds, 600);
assert.equal(normalizeFestivalFood({ echoSeconds: 999 }).echoSeconds, 600);
assert.equal(normalizeFestivalFood({ echoSeconds: -10 }).echoSeconds, 0);
assert.equal(normalizeFestivalFood({ echoSeconds: 135 }).echoSeconds, 135);
assert.equal(normalizeFestivalFood({ assumeEcho: true, echoSeconds: 0 }).echoSeconds, 0);
assert.equal(foodTimer(auto, first, 1000)?.durationSeconds, 1800);
const initial = foodTimer(withEcho, first, 1000)!;
assert.equal(initial.endsAtMs, 1801000);
assert.deepEqual(foodCallout(initial, 1000), { bite: true, echo: 600 });
assert.deepEqual(foodCallout(initial, 6000), { bite: true });
assert.deepEqual(foodCallout(foodTimer(auto, first, 1000)!, 1000), { bite: true, echo: 0 });
assert.equal(foodCallout(foodTimer(withEcho, { ...shared, Estimated: false }, 1000)!, 1000), undefined);
assert.equal(foodTimer(withEcho, { ...revised, Estimated: false }, 1146000)?.endsAtMs, 1801000);
assert.equal(foodTimer(withEcho, shared, 1201000), undefined);
assert.equal(foodTimer(withEcho, { ...first, Kind: "expiring" }, 1000)?.endsAtMs, 61000);
assert.equal(foodCallout(initial, 11000), undefined);
assert.equal(foodTimer(withEcho, { ...first, SelfPlaced: true }, 1000)?.secondBiteHint, false);
assert.equal(foodTimer(withEcho, { ...first, Kind: "expiring" }, 1000)?.echoHintSeconds, 0);
assert.equal(foodTimer({ ...withEcho, manual: true, minutes: 20 }, first, 1000)?.durationSeconds, 1200);
assert.equal(foodTimer({ ...withEcho, echoSeconds: 150 }, shared, 1000)?.durationSeconds, 1200);
assert.equal(foodTimer({ ...withEcho, echoSeconds: 150 }, revised, 1146000)?.durationSeconds, 1200);
assert.equal(foodTimer(withEcho, { ...first, Estimated: false, DurationSeconds: 2400 }, 1000)?.echoHintSeconds, 0);
assert.equal(foodPreview(withEcho, -2, 10000000).secondBiteHint, true);
assert.equal(foodPreview(withEcho, -2, 10000000).durationSeconds, 1800);
for (const minutes of [20, 30] as const) {
    const config = { ...initialFood, enabled: true, manual: true, minutes };
    const thresholds = foodThresholds(minutes);
    assert.deepEqual(thresholds, minutes === 20 ? [1200,900,600,300,60] : [1800,1350,900,450,60]);
    const now = 9_000_000;
    const cycle = foodPreview(config, -1, now);
    for (const [i, seconds] of thresholds.entries()) {
        const preview = foodPreview(config, i, now);
        assert.equal(preview.endsAtMs, now + seconds * 1000);
        assert.equal(foodStage(seconds, minutes * 60), i);
        assert.equal(foodStage(foodRemaining(cycle, now + 1500 * i), minutes * 60), i);
        if (i > 0) assert.equal(foodStage(seconds + .001, minutes * 60), i - 1);
    }
    assert.equal(foodTimer(config,{Kind:"applied", AtMs:now},now)?.endsAtMs,now+minutes*60000);
    assert.equal(foodTimer(config,{Kind:"expiring", AtMs:now},now)?.endsAtMs,now+60000);
    assert.equal(foodTimer(config,{Kind:"removed", AtMs:now},now),undefined);
    assert.equal(foodTimer(config,{Kind:"expiring", AtMs:now},now+60000),undefined);
}
assert.equal(foodClock(59.01), "1:00");
assert.equal(foodClock(.01), "0:01");
assert.equal(foodClock(1350), "22:30");
assert.equal(foodClock(5400), "1:30:00");
assert.equal(foodClock(3599), "59:59");
assert.equal(foodClock(86400), "24:00:00");
assert.deepEqual(foodThresholds(90), [5400,1800,1200,600,60]);
for (const [seconds, stage] of [[5400,0],[1801,0],[1800.001,0],[1800,1],[1200,2],[600,3],[60,4]]) {
    assert.equal(foodStage(seconds, 5400), stage);
}
const longMeal = normalizeEffectTimerSettings({ festivalFood: { enabled: true, minutes: 90 } }).festivalFood;
assert.equal(foodTimer(longMeal, {Kind: "applied", AtMs: 1000}, 1000)?.endsAtMs, 5401000);
assert.equal(foodPreview(longMeal, 0, 10_000_000).durationSeconds, 5400);

const settings = normalizeEffectTimerSettings({
    rules: {
        boost: {
            key: "boost",
            enabled: true,
            sourceType: "skill",
            sourceId: 21002,
            name: "测试增益",
            durationSeconds: 7.5,
            alwaysVisible: true,
            targetMode: "monster",
            orientation: "vertical",
            scalePercent: 135,
            opacityPercent: 65,
            x: 810,
            y: 240,
        },
    },
});

assert.deepEqual(settings.rules.boost, {
    key: "boost",
    enabled: true,
    sourceType: "skill",
    sourceId: 21002,
    name: "测试增益",
    durationSeconds: 7.5,
    alwaysVisible: true,
    targetMode: "monster",
    orientation: "vertical",
    scalePercent: 135,
    opacityPercent: 65,
    x: 810,
    y: 240,
});

const clamped = normalizeEffectTimerSettings({ rules: { x: {
    sourceId: 0, durationSeconds: 0, scalePercent: 900, opacityPercent: 0, x: 99_999, y: -99_999,
} } });
assert.equal(clamped.rules.x.sourceId, 0, "condition ID 0 remains selectable after saving");
assert.equal(normalizeEffectTimerSettings({ rules: { skill: { sourceType: "skill", sourceId: 0 } } }).rules.skill.sourceId, 1);
assert.equal(clamped.rules.x.durationSeconds, 0.1);
assert.equal(clamped.rules.x.scalePercent, 200);
assert.equal(clamped.rules.x.opacityPercent, 20);
assert.equal(clamped.rules.x.x, 32_000);
assert.equal(clamped.rules.x.y, -32_000);

const overlaySource = await readFile(new URL("../src/components/SkillCooldownOverlay.vue", import.meta.url), "utf8");
const appSource = await readFile(new URL("../src/App.vue", import.meta.url), "utf8");
assert.match(overlaySource, /v-if="item\.orientation !== 'vertical'"/, "vertical timers omit the effect name");
assert.match(overlaySource, /effect-timer-track[\s\S]*?effect-timer-remaining/, "remaining time is centered inside the progress track");
assert.match(overlaySource, /Math\.pow\(progress, \.85\)[\s\S]*?linear-gradient/, "timer colour moves from cool hues to red near expiry");
assert.match(overlaySource, /\.effect-timer-card\s*\{[\s\S]*?background:\s*none;[\s\S]*?box-shadow:\s*none;/, "effect timers have no redundant outer card");
assert.match(overlaySource, /effect-vertical[\s\S]*?width:\s*32px;[\s\S]*?height:\s*120px;/, "vertical timers keep a thick readable track");
assert.match(appSource, /Always merge the bundled CN snapshot[\s\S]*?await ensureCnResourceNames\(\)/, "bundled CN names always override an empty or stale cache");

console.log("effect timer settings normalize skill/condition bars and visual bounds");

for (const skillId of [40001, 41001, 42001, 43001, 44001]) {
    const rules = normalizeEffectTimerSettings({ rules: {
        transform: { sourceType: "skill", sourceId: skillId, targetMode: "self", alwaysVisible: true },
        ordinary: { sourceType: "skill", sourceId: 21002, targetMode: "self" },
        monster: { sourceType: "skill", sourceId: skillId, targetMode: "monster" },
    } }).rules;
    const runtime: Record<string, EffectTimerRuntime> = Object.fromEntries(Object.keys(rules).map(key =>
        [key, { startedAtMs: 100123, endsAtMs: 1900123, targetId: "self", generation: 1 }]));
    const list = Object.values(rules);
    assert.equal(endTransformationEffectTimers(list, runtime, "other", skillId, 102000), false);
    assert.equal(endTransformationEffectTimers(list, runtime, "self", skillId, 99999), false, "old cancellation cannot clear a new cast");
    assert.equal(endTransformationEffectTimers(list, runtime, "self", 21002, 102000), false);
    assert.equal(endTransformationEffectTimers(list, runtime, "self", skillId, 102000), true);
    assert.deepEqual(Object.keys(runtime).sort(), ["monster", "ordinary"], "only the matching local transformation ends");
    assert.equal(rules.transform.alwaysVisible, true, "empty-bar preference is preserved");
    assert.equal(endTransformationEffectTimers(list, runtime, "self", skillId, 102000), false, "duplicate cancellation is harmless");
    runtime.transform = { startedAtMs: 103123, endsAtMs: 1903123, targetId: "self", generation: 2 };
    assert.equal(endTransformationEffectTimers(list, runtime, "self", 0), true, "death/session reset clears transformations without a skill id");
}
console.log("Transformation duration cancellation verified for human, elf and giant; unrelated timers and empty-bar settings preserved.");
