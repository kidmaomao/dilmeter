import assert from 'node:assert/strict';
import { createServer } from 'vite';
import { fileURLToPath } from 'node:url';
const server = await createServer({ configFile:false, root:fileURLToPath(new URL('..',import.meta.url)), logLevel:'error', server:{middlewareMode:true,hmr:false,ws:false}, optimizeDeps:{noDiscovery:true} });
try {
    const { availableBossSkills, bossSkillCatalog, findBossSkill, normalizeBossSkillRules, createBossSkillRule } = await server.ssrLoadModule('/src/bossSkillReminder.ts');
    const { bossSkillAction, bossSkillTiming } = await server.ssrLoadModule('/src/bossSkillDescriptions.ts');
    const { normalizeBossMechanicAlertSettings, saveBossMechanicAlertSettings, loadBossMechanicAlertSettings } = await server.ssrLoadModule('/src/bossMechanicAlert.ts');
    const { makeReminderProfile, saveReminderProfileStore, loadReminderProfileStore } = await server.ssrLoadModule('/src/reminderProfiles.ts');
    const values = new Map();
    globalThis.localStorage = { getItem:key => values.get(key) ?? null, setItem:(key,value) => values.set(key,value) };
    assert.equal(bossSkillCatalog.length,13);
    assert.equal(bossSkillCatalog.flatMap(availableBossSkills).length,106);
    const independentKeys=['boss-skill:miel:52401','boss-skill:miel-remorse:52401','boss-skill:miel:52407','boss-skill:miel-remorse:52407','boss-skill:perlon:52419'];
    for (const key of independentKeys) {
        const {boss,skill}=findBossSkill(key);
        assert.ok(!availableBossSkills(boss).some(s=>s.id===skill.id),`${key} should not appear in the skill selector`);
    }
    const key='boss-skill:brontas:52350';
    const rules=normalizeBossSkillRules({[key]:{...createBossSkillRule(-100,250),show:false,delays:[8,3,5,3,NaN,-1,301],sound:{kind:'custom',soundId:'abc',name:'云希-躲避.mp3'}},...Object.fromEntries(independentKeys.map(key=>[key,createBossSkillRule()])), 'boss-skill:brontas:23002':createBossSkillRule()});
    assert.deepEqual(Object.keys(rules),[key]);
    assert.deepEqual(rules[key].delays,[3,5,8]);
    assert.equal(findBossSkill('boss-skill:miel:52402').skill.existingMechanic,undefined);
    assert.equal(findBossSkill('boss-skill:miel:52407').skill.existingMechanic,'miel-orb');
    for (const group of ['miel','miel-remorse']) {
        const {boss,skill}=findBossSkill(`boss-skill:${group}:52404`);
        assert.equal(bossSkillAction(skill).label,'飞天砸地');
        assert.match(bossSkillTiming(boss,skill),/不再等落地/);
        assert.equal(bossSkillAction(findBossSkill(`boss-skill:${group}:52402`).skill).label,'红圈蓄满爆炸');
    }
    assert.equal(bossSkillAction({id:99999}),undefined,'unverified actions must not be invented');
    for (const key of ['boss-skill:vertrag:52301','boss-skill:vertrag:52302','boss-skill:perlon:52418','boss-skill:brontas:52354','boss-skill:miel:52403','boss-skill:miel-remorse:52406']) {
        const {boss,skill}=findBossSkill(key);
        assert.match(bossSkillTiming(boss,skill),/准备|蓄力|起手/);
    }
    const uncalibrated=findBossSkill('boss-skill:vertrag:52303');
    assert.match(bossSkillTiming(uncalibrated.boss,uncalibrated.skill),/尚未逐项校准/);
    const settings=normalizeBossMechanicAlertSettings({volume:39,scalePercent:130,skillRules:rules,rules:{'miel-orb':{enabled:true,x:321,countdownSeconds:18,soundMode:'custom',customSoundId:'orb-sound'}}});
    saveBossMechanicAlertSettings(settings);
    assert.deepEqual(loadBossMechanicAlertSettings().skillRules,rules);
    assert.equal(loadBossMechanicAlertSettings().volume,39);
    assert.equal(loadBossMechanicAlertSettings().rules['miel-orb'].enabled,true);
    assert.equal(loadBossMechanicAlertSettings().rules['miel-orb'].x,321);
    assert.equal(loadBossMechanicAlertSettings().rules['miel-orb'].countdownSeconds,18);
    assert.equal(loadBossMechanicAlertSettings().rules['miel-orb'].customSoundId,'orb-sound');
    const snapshot={buffRules:{},debuffSettings:{rules:{}},skillCooldownSettings:{rules:{}},bossMechanicSettings:settings,effectTimerSettings:{rules:{}}};
    const profile=makeReminderProfile('Boss 技能',snapshot,'test');
    assert.deepEqual(profile.bossMechanicSettings.skillRules,rules);
    settings.skillRules[key].delays[0]=99;
    assert.deepEqual(profile.bossMechanicSettings.skillRules[key].delays,[3,5,8]);
    saveReminderProfileStore({activeProfileId:'test',profiles:[profile]});
    assert.deepEqual(loadReminderProfileStore(snapshot).profiles[0].bossMechanicSettings.skillRules[key].delays,[3,5,8]);
    assert.deepEqual(normalizeBossMechanicAlertSettings({}).skillRules,{});
    console.log('Boss skill catalog, independent-mechanic hiding and settings preservation, stage normalization, independent sound/display, storage and profile copy passed.');
} finally { await server.close(); }
