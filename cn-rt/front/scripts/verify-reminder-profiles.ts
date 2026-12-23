import { strict as assert } from "node:assert";
import { createServer } from "vite";
import { fileURLToPath } from "node:url";
const server = await createServer({ configFile: false, root: fileURLToPath(new URL("..", import.meta.url)), logLevel: "error", server: { middlewareMode: true, hmr: false, ws: false }, optimizeDeps: { noDiscovery: true, include: [] } });
try {

const values = new Map<string, string>();
Object.defineProperty(globalThis, "localStorage", {
    value: {
        getItem: (key: string) => values.get(key) ?? null,
        setItem: (key: string, value: string) => values.set(key, String(value)),
    },
});

const {
    loadReminderProfileStore,
    makeReminderProfile,
    saveReminderProfileStore,
} = await server.ssrLoadModule("/src/reminderProfiles.ts");
const { loadBuffOverlaySettings, orderedBuffAlertRules, saveBuffOverlaySettings } = await server.ssrLoadModule("/src/buffAlert.ts");

const fallback = {
    buffRules: { 680: { ccId: 680, overlayEnabled: true }, 192: { ccId: 192, overlayEnabled: true } },
    debuffSettings: {
        overlayEnabled: true,
        firstRoundGraceSeconds: 10,
        iconSize: 30,
        volume: 80,
        forcedBossRaceIds: [7615],
        soundMode: "electronic",
        customSoundId: "",
        customSoundName: "",
        rules: { 504: { ccId: 504, enabled: true, warningSeconds: 8, order: 0, soundEnabled: true, soundMode: "voice", customSoundId: "", customSoundName: "" } },
    },
    aimReminder: {
        enabled: true,
        alwaysVisible: true,
        weaponRange: 2100,
        rangeIdentificationLevel: 12,
        calibrationPercent: 35,
        ergSpeedPercent: 220,
        fineTuneSeconds: -0.08,
        scalePercent: 115,
        x: 720,
        y: 340,
    },
    skillRules: { 54151: { skillId: 54151, enabled: true, cooldownSeconds: 12 } },
    bossMechanicSettings: {
        volume: 70,
        x: 940,
        y: 260,
        scalePercent: 125,
        rules: { "miel-spear": { key: "miel-spear", enabled: true, skillId: 52402 } },
    },
    effectTimerSettings: {
        rules: { boost: { key: "boost", enabled: true, sourceType: "condition", sourceId: 123, name: "伤害增益", durationSeconds: 12, alwaysVisible: false, targetMode: "self", orientation: "horizontal", scalePercent: 100, opacityPercent: 80, x: 700, y: 300 } },
    },
    playerBuffIds: [680, 1023],
    playerBuffFavoriteIds: [680],
    playerBuffUsesDefaults: false,
};
const initial = loadReminderProfileStore(fallback as never);
const rotation = await server.ssrLoadModule("/src/timelineReminder.ts");
const chargedPlan = rotation.normalizeTimeline({plan:[
    {id:59085,name:"牺牲之惩戒",cd:30,type:"variable",readyLead:10,priority:1},
    {id:59047,name:"烬火引燃",cd:0,readyLead:3,priority:2},
    {id:30102,name:"雷击",priority:3},
]});
assert.equal(rotation.timelineChargeKind(59085),"charge");
assert.equal(rotation.timelineChargeKind(59047),"hybrid");
assert.equal(rotation.timelineChargeKind(30102),undefined);
assert.equal(chargedPlan.plan[0].cd,0);
assert.equal(chargedPlan.plan[0].readyLead,0);
assert.equal(chargedPlan.plan[1].cd,36);
assert.equal(chargedPlan.plan[1].readyLead,0);
assert.equal(rotation.timelineSkill(59047,"烬火引燃","",12).cd,12);
assert.equal(rotation.timelineSkill(59085,"牺牲之惩戒","",12).cd,0);
assert.equal(rotation.timelineWaitingForCharge({energy:99}),true);
assert.equal(rotation.timelineWaitingForCharge({energy:100}),false);
assert.equal(rotation.timelineWaitingForCharge({energy:-1}),true);
const chargeFrame = rotation.timelineSample(chargedPlan,100000);
assert.deepEqual(chargeFrame.slots.map((s:{id:number})=>s.id),[30102,59085,59047]);
assert.equal(chargeFrame.slots[1].energy,65);
assert.equal(chargeFrame.slots[1].readyAtMs,0);
assert.equal(chargeFrame.slots[2].energy,65);
assert.ok(chargeFrame.slots[2].readyAtMs > 100000);
assert.equal(rotation.timelineForecast({...chargeFrame,buff:{endsAtMs:200000}},100000).covered,1);
chargedPlan.plan[0].reserve = chargedPlan.plan[1].reserve = true;
const chargeHand = rotation.timelineSample(chargedPlan,100000,false,"reserve");
assert.equal(chargeHand.reserves[0].energy,65);
assert.equal(chargeHand.reserves[0].readyAtMs,0);
assert.equal(chargeHand.reserves[1].energy,65);
assert.ok(chargeHand.reserves[1].readyAtMs > 100000);
const timeline = initial.profiles[0].timeline;
assert.equal(timeline.audio.quietSeconds, 3);
for (const [cd, sound, expected] of [[0,"auto",false],[3,"auto",false],[3.1,"auto",true],[0,"default",true],[12,"none",false]]) {
    assert.equal(rotation.timelineAudible({soundMode:sound},cd,timeline.audio),expected);
}
assert.equal(rotation.timelineAudible({soundMode:"default"},0,{...timeline.audio,enabled:false}),false);
const exampleBuff = {...rotation.timelineSkill(59002,"Song","",0,1,"buff"),buffStyle:"mage",buffColor:"#88aafa"};
const exampleFrame = rotation.timelineSample({...timeline,plan:[exampleBuff]},100000);
assert.equal(exampleFrame.buffs[0].buffStyle,"mage");
assert.equal(exampleFrame.buffs[0].buffColor,"#88aafa");
assert.deepEqual(rotation.timelineSize(exampleFrame,100000),{x:600,y:410,width:214,height:38});
assert.equal(timeline.enabled, false, "legacy profiles opt out of timeline reminders");
assert.equal("opacity" in timeline || "dpiPercent" in timeline, false, "appearance belongs to common settings");
const frame = rotation.timelineSample(timeline, 100000);
assert.deepEqual(frame.slots.map((s: { key: string }) => s.key), ["2","3","1","4"]);
assert.equal(frame.slots[0].group, frame.slots[1].group);
assert.deepEqual(timeline.plan.map((s:{id:number,cd:number,priority:number})=>[s.id,s.cd,s.priority]),
    [[59041,17,1],[59040,10,1],[30102,0,3],[59047,36,2],[59042,60,3]]);
assert.equal(frame.reserves[0].id,59042);
assert.equal(frame.reserves[0].readyAtMs,0);
assert.equal(rotation.timelineSample(timeline,100000,false,"reserve").reserves[0].readyAtMs,101500);
assert.deepEqual(rotation.timelineSize(frame,100000),{x:546,y:410,width:258,height:86});
const song=rotation.timelineSkill(53101,"Song","Z",10,1,"buff");
const withBuff={...timeline,plan:[...timeline.plan,song]};
const buffFrame=rotation.timelineSample(withBuff,100000);
assert.equal(buffFrame.buffs.length,1);
assert.equal(buffFrame.slots.length,4);
assert.equal(rotation.timelineForecast(buffFrame,100000).covered,3);
assert.equal(rotation.timelineForecast(buffFrame,109000).span,0);
assert.equal(frame.direction,"right");
assert.equal(frame.queueLabels,false);
assert.equal(rotation.timelineSample({...timeline,queueLabels:true},100000).queueLabels,true);
assert.equal(rotation.timelineSample({...timeline,labels:false,queueLabels:true},100000).queueLabels,false);
assert.equal(rotation.timelineLabel("音波洗礼",6),"音波洗礼");
assert.equal(rotation.timelineLabel("克劳狄斯的阴谋",6),"克劳狄…阴谋");
assert.equal(rotation.timelineLabel("救赎回音",4),"救赎回音");
assert.equal(rotation.normalizeTimeline({...timeline,direction:"sideways"}).direction,"right");
const vertical = rotation.timelineSample({...withBuff,direction:"up"},100000);
assert.deepEqual(rotation.timelineSize(vertical,100000),{x:600,y:250,width:160,height:324});
const hold=rotation.timelineSample(timeline,100000,false,"hold");
assert.equal(hold.slots[0].key,"1");
assert.deepEqual(hold.held.map((s: {key:string}) => s.key), ["2","3"]);
assert.equal(hold.held[1].sinceMs,98900);
assert.equal(hold.held[0].sinceMs,97600);
assert.deepEqual(rotation.timelineSize(hold,100000),{x:498,y:410,width:222,height:115});
assert.equal(rotation.timelineSize({...hold,direction:"down"},100000).y,268);
const standalone=rotation.timelineSample({...timeline,plan:[song],coverage:"off"},100000);
assert.equal(standalone.slots.length,0);
assert.equal(standalone.buff,undefined);
assert.equal(rotation.timelineSize(standalone,100000).height,22);
assert.equal(rotation.normalizeTimeline({...timeline,reserveId:59040}).plan[0].link,false);
assert.equal(rotation.normalizeTimeline({...withBuff,reserveId:song.id}).plan.at(-1).reserve,undefined);
const hand=rotation.timelineSample({...timeline,plan:timeline.plan.map((s:{id:number})=>({...s,reserve:[30102,59047,59042].includes(s.id)}))},100000,false,"hold");
assert.equal(hand.reserves.length,3);
assert.equal(hand.slots.length,1);
assert.equal(rotation.timelineSize(hand,100000).width,218);
const heldOnly = { ...hold, reserves: [] };
assert.equal(rotation.timelineFan(heldOnly).span,48);
assert.equal(rotation.timelineSize(heldOnly,100000).width,168);
assert.equal(rotation.timelineSize({...heldOnly,direction:"up"},100000).height,196);
assert.equal(rotation.timelineSize({...hold,direction:"left"},100000).x,552);
const legacy = rotation.normalizeTimeline({ ...timeline, plan: [
    { ...timeline.plan[0], repeat: 3, groupRepeat: undefined },
    { ...timeline.plan[1], repeat: 7, groupRepeat: undefined },
] });
assert.deepEqual(legacy.plan.map((s: {repeat: number; groupRepeat: number}) => [s.repeat,s.groupRepeat]), [[1,3],[1,1]]);
legacy.plan[0].groupRepeat = 1;
legacy.plan[1].repeat = 3;
assert.deepEqual(rotation.timelineSample(legacy,100000).slots.map((s: { repeat: number }) => s.repeat), [1,3]);
const ranked = rotation.normalizeTimeline(timeline);
rotation.rankTimelineSkill(ranked.plan,30102,0);
assert.deepEqual(rotation.timelinePriorities(ranked.plan).map((s: {id: number}) => s.id),[30102,59041,59040,59047]);
assert.equal(ranked.plan[0].link,true);
assert.equal(rotation.timelineSample(ranked,100000).slots[0].id,30102);
for (const direction of ["up","down","left","right"]) {
    for (const item of [frame,hold,hand,heldOnly,vertical]) {
        const f = { ...item, direction };
        const size = rotation.timelineSize(f,100000), fan = rotation.timelineFan(f);
        assert.equal(size.x - fan.dx + 36,636);
        assert.equal(size.y - fan.dy + 42,452);
    }
}
const blank = rotation.normalizeTimeline({...timeline,enabled:true,plan:timeline.plan.map((s:{id:number})=>({...s,key:"",repeat:110}))});
assert.equal(blank.enabled,true);
assert.ok(blank.plan.every((s:{key:string})=>s.key===""));
assert.equal(blank.plan[0].repeat,99);
assert.equal(blank.plan.at(-1).repeat,1);
assert.equal(rotation.timelineSkill(59041,"Chain").key,"");
const unbound = rotation.timelineSample(blank,100000,false,"hold");
assert.equal(unbound.held[0].key,"");
assert.equal(unbound.reserves[0].key,"");
timeline.direction = "down";
timeline.queueLabels = true;
assert.equal(rotation.timelineSize(rotation.timelineSample(timeline,100000,true),100000).width,286);
assert.equal(rotation.timelineGrade(25,26).grade,"SS");
assert.equal(rotation.timelineGrade(0,0).grade,"—");
const sixIds=[10,11,12,10,11,13];
const six=rotation.normalizeTimeline({enabled:true,plan:sixIds.map((id,i)=>({
    ...rotation.timelineSkill(id,["光辉之审判","无限连击","盾牌重装","风车"][id-10],String(id-9),i===0?5:0,id-9),
    link:i<5,repeat:i===3?2:1,
}))});
assert.equal(six.enabled,true);
assert.deepEqual(six.plan.map((s:{key:string})=>s.key),["1","2","3","1","2","4"]);
assert.equal(six.plan[3].cd,5);
assert.equal(six.plan[3].repeat,2);
assert.equal(six.plan[0].repeat,1);
assert.deepEqual(rotation.timelinePriorities(six.plan).map((s:{id:number})=>s.id),[10,11,12,13]);
const sixFrame=rotation.timelineSample(six,100000);
assert.deepEqual(sixFrame.slots.map((s:{id:number})=>s.id),sixIds);
assert.deepEqual(sixFrame.slots.map((s:{position:number})=>s.position),[1,2,3,4,5,6]);
assert.deepEqual(rotation.normalizeTimeline(JSON.parse(JSON.stringify(six))),six);
const separated=six.plan.map((s: {link:boolean})=>({...s,link:false}));
assert.deepEqual(rotation.moveTimelineGroup(separated,separated[3],1).map((s:{id:number})=>s.id),[10,11,12,11,10,13]);
assert.equal(rotation.normalizeTimeline({enabled:true,plan:[song,song]}).enabled,false);
assert.equal(rotation.normalizeTimeline({enabled:true,plan:[six.plan[0],{...six.plan[3],reserve:true}]}).enabled,false);
timeline.enabled = true;
timeline.plan = rotation.moveTimelineGroup(timeline.plan, 30102, -1);
timeline.plan[0].cd = 1.5;
timeline.plan[0].castSound = {soundMode:"none"};
timeline.plan[0].readySound = {soundMode:"custom",customSoundId:"a".repeat(64),customSoundName:"TTS 测试"};
timeline.plan[0].readyLead = 0;
timeline.audio.quietSeconds = 4;
timeline.audio.volume = 35;
timeline.plan[0].key = timeline.plan[1].key = "";
timeline.plan[1].repeat = 99;
assert.equal(initial.profiles.length, 1);
assert.equal(initial.profiles[0].skillRules[54151].cooldownSeconds, 12);
assert.equal(initial.profiles[0].debuffSettings.rules[504].soundMode, "voice");
assert.deepEqual(initial.profiles[0].debuffSettings.forcedBossRaceIds, [7615]);
assert.equal(initial.profiles[0].bossMechanicSettings.scalePercent, 125);
assert.deepEqual(initial.profiles[0].aimReminder, fallback.aimReminder);
assert.equal(initial.profiles[0].effectTimerSettings.rules.boost.durationSeconds, 12);

assert.equal(initial.profiles[0].burstSettings.enabled, false, "legacy profiles safely add disabled burst settings");
initial.profiles[0].burstSettings.enabled = true;
initial.profiles[0].burstSettings.rules[59005].cast.x = -120;
const second = makeReminderProfile("人偶方案", {
    ...fallback,
    buffRules: { 680: { ...fallback.buffRules[680], order: 0 }, 192: { ...fallback.buffRules[192], order: 1 } },
    skillRules: { 59167: { skillId: 59167, enabled: true, cooldownSeconds: 20 } },
} as never);
initial.profiles.push(second);
initial.activeProfileId = second.id;
saveReminderProfileStore(initial);

const reloaded = loadReminderProfileStore(fallback as never);
assert.equal(reloaded.profiles[0].timeline.enabled,true);
assert.equal(reloaded.profiles[0].timeline.direction,"down");
assert.equal(reloaded.profiles[0].timeline.plan.at(-1).reserve,true);
assert.deepEqual(reloaded.profiles[0].timeline.plan.slice(0,2).map((s: { id:number }) => s.id),[30102,59041]);
assert.equal(reloaded.profiles[0].timeline.plan[0].cd,1.5);
assert.equal(reloaded.profiles[0].timeline.plan[0].castSound.soundMode,"none");
assert.equal(reloaded.profiles[0].timeline.plan[0].readySound.customSoundId,"a".repeat(64));
assert.equal(reloaded.profiles[0].timeline.plan[0].readyLead,0);
assert.equal(reloaded.profiles[0].timeline.audio.quietSeconds,4);
assert.equal(reloaded.profiles[0].timeline.audio.volume,35);
assert.equal(reloaded.profiles[0].timeline.plan[1].repeat,99);
assert.equal(reloaded.profiles[0].timeline.queueLabels,true);
assert.equal(reloaded.profiles[0].timeline.plan[0].key,"");
assert.equal(reloaded.profiles[0].timeline.plan[1].key,"");
assert.equal(reloaded.profiles[1].timeline.enabled,false);
assert.equal(reloaded.profiles[1].timeline.plan[0].id,59041);
Object.defineProperty(globalThis, "window", { value: new EventTarget() });
for (const [index, expected] of [[0, [192, 680]], [1, [680, 192]]] as const) {
    const overlay = loadBuffOverlaySettings();
    overlay.rules = reloaded.profiles[index].buffRules;
    saveBuffOverlaySettings(overlay);
    const ids = orderedBuffAlertRules(loadBuffOverlaySettings().rules).map((rule: { ccId: number }) => rule.ccId);
    assert.deepEqual(ids, expected, "each profile retains its Buff order through overlay settings storage");
}
assert.equal(reloaded.activeProfileId, second.id);
assert.equal(reloaded.profiles[1].name, "人偶方案");
assert.equal(reloaded.profiles[1].skillRules[59167].cooldownSeconds, 20);
assert.equal(reloaded.profiles[1].debuffSettings.rules[504].ccId, 504);
assert.deepEqual(reloaded.profiles[1].debuffSettings.forcedBossRaceIds, [7615]);
assert.equal(reloaded.profiles[1].bossMechanicSettings.x, 940);
assert.deepEqual(reloaded.profiles[1].aimReminder, fallback.aimReminder);
assert.equal(reloaded.profiles[1].effectTimerSettings.rules.boost.opacityPercent, 80);

assert.equal(reloaded.profiles[0].burstSettings.enabled, true);
assert.equal(reloaded.profiles[0].burstSettings.rules[59005].cast.x, -120);
assert.equal(reloaded.profiles[1].burstSettings.enabled, false);
console.log("multiple Buff, Debuff, aim reminder, skill cooldown, effect timer and Boss mechanic profiles verified");

} finally { await server.close(); }
