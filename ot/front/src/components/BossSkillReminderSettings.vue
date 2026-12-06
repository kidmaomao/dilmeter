<template>
    <section class="boss-skill-settings" aria-label="Boss 主动技能提醒">
        <strong>主动技能提醒</strong>
        <p>先选 Boss，再选技能。同一 Boss 的难度共用设置；已有独立提示的技能沿用原设置。</p>
        <div class="selection">
            <label>Boss
                <select v-model="bossKey" aria-label="选择 Boss" @change="skillId = availableSkills[0]?.id || 0">
                    <optgroup v-for="dungeon in dungeons" :key="dungeon" :label="dungeon">
                        <option v-for="boss in bossSkillCatalog.filter(b => b.dungeon === dungeon)" :key="boss.key" :value="boss.key">{{ boss.name }}</option>
                    </optgroup>
                </select>
            </label>
            <label>技能
                <select v-model.number="skillId" aria-label="选择主动技能" :disabled="!availableSkills.length">
                    <option v-if="!availableSkills.length" :value="0">暂无可添加的技能</option>
                    <option v-for="skill in availableSkills" :key="skill.id" :value="skill.id">{{ skill.name }}{{ bossSkillAction(skill) ? ` · ${bossSkillAction(skill)!.label}` : '（动作待核对）' }}</option>
                </select>
            </label>
            <button type="button" :disabled="!selectedSkill || Boolean(modelValue[selectedKey])" @click="addRule">{{ modelValue[selectedKey] ? '已添加' : '添加提醒' }}</button>
        </div>
        <div v-if="selectedSkill" class="skill-help" aria-label="所选技能说明">
            <p><strong>动作：</strong>{{ bossSkillAction(selectedSkill)?.description || '动作待核对，暂用游戏原名。' }}</p>
            <p><strong>计时起点：</strong>{{ bossSkillTiming(selectedBoss, selectedSkill) }}</p>
        </div>
        <p>以捕获到的起手或首段执行为计时起点；部分技能无法提前识别抬手，请实战校准延迟。</p>
        <p>延迟均从本次技能触发开始计算：0 秒立即提醒；例如 3、5、8 秒会提醒三次。每次显示 3 秒，音效与显示可分别关闭。</p>
        <article v-for="entry in entries" :key="entry.key">
            <header><strong>{{ entry.boss.name }} · {{ entry.skill.name }}{{ bossSkillAction(entry.skill) ? ` · ${bossSkillAction(entry.skill)!.label}` : '' }}</strong><button type="button" @click="removeRule(entry.key)">移除</button></header>
            <div class="skill-help">
                <p><strong>动作：</strong>{{ bossSkillAction(entry.skill)?.description || '动作外观待核对。' }}</p>
                <p><strong>计时起点：</strong>{{ bossSkillTiming(entry.boss, entry.skill) }}</p>
            </div>
            <div class="row">
                <label><input v-model="entry.rule.enabled" type="checkbox" @change="changed" />启用提醒</label>
                <label><input v-model="entry.rule.show" type="checkbox" @change="changed" />显示提醒</label>
                <label>X <input v-model.number="entry.rule.x" type="number" min="-32000" max="32000" step="1" @input="changed" /></label>
                <label>Y <input v-model.number="entry.rule.y" type="number" min="-32000" max="32000" step="1" @input="changed" /></label>
                <HealerSoundPicker v-model="entry.rule.sound" :volume="volume" :label="entry.skill.name" :general-only="true" @update:model-value="changed" @notice="message = $event" @error="message = $event" />
            </div>
            <div class="row">
                <label v-for="(_, index) in entry.rule.delays" :key="index">第 {{ index + 1 }} 次
                    <input v-model.number="entry.rule.delays[index]" type="number" min="0" max="300" step="0.1" :aria-label="`${entry.skill.name}第${index+1}次延迟秒数`" @input="changed" />秒
                    <button v-if="entry.rule.delays.length > 1" type="button" :aria-label="`删除第${index+1}次提醒`" @click="entry.rule.delays.splice(index,1); changed()">×</button>
                </label>
                <button type="button" :disabled="entry.rule.delays.length >= 8" @click="entry.rule.delays.push(Math.min(300, Math.max(...entry.rule.delays) + 1)); changed()">增加一段</button>
                <button type="button" :disabled="previewPending" @click="preview(entry.key, entry.rule)">按此时序预览</button>
            </div>
        </article>
        <p v-if="!entries.length" class="hint">尚未添加主动技能提醒。</p>
        <div v-if="previewing" class="row"><span>正在按设定时序预览（不需要进入战斗）</span><button type="button" @click="stopPreview">停止预览</button></div>
        <p v-if="message" role="status">{{ message }}</p>
    </section>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from 'vue';
import { availableBossSkills, bossSkillCatalog, bossSkillKey, createBossSkillRule, findBossSkill, normalizeBossSkillRules, type BossSkillRule } from '@/bossSkillReminder';
import HealerSoundPicker from './HealerSoundPicker.vue';
import { bossSkillAction, bossSkillTiming } from '@/bossSkillDescriptions';
const props = defineProps<{ modelValue: Record<string, BossSkillRule>; volume: number; scalePercent: number; defaultX: number; defaultY: number }>();
const emit = defineEmits<{ 'update:modelValue': [value: Record<string, BossSkillRule>]; change: [] }>();
const dungeons = [...new Set(bossSkillCatalog.map(b => b.dungeon))];
const bossKey = ref(bossSkillCatalog[0].key);
const selectedBoss = computed(() => bossSkillCatalog.find(b => b.key === bossKey.value) || bossSkillCatalog[0]);
const availableSkills = computed(() => availableBossSkills(selectedBoss.value));
const skillId = ref(availableSkills.value[0]?.id || 0);
const selectedSkill = computed(() => availableSkills.value.find(s => s.id === skillId.value));
const selectedKey = computed(() => selectedSkill.value ? bossSkillKey(selectedBoss.value, selectedSkill.value) : '');
const entries = computed(() => Object.entries(props.modelValue).flatMap(([key, rule]) => {
    const definition = findBossSkill(key); return definition && !definition.skill.existingMechanic ? [{ key, rule, ...definition }] : [];
}));
const message = ref(''), previewing = ref(false), previewPending = ref(false);
let previewTimer: ReturnType<typeof setTimeout> | undefined;
function changed() { emit('change'); }
function addRule() {
    if (!selectedSkill.value || selectedSkill.value.existingMechanic || props.modelValue[selectedKey.value]) return;
    emit('update:modelValue', { ...props.modelValue, [selectedKey.value]: createBossSkillRule(props.defaultX, props.defaultY) }); changed();
}
function removeRule(key: string) {
    const rules = { ...props.modelValue }; delete rules[key]; emit('update:modelValue', rules); changed();
    void stopPreview();
}
async function sendPreview(body: object) {
    const response = await fetch('/api/boss_skill_preview', { method:'POST', headers:{'Content-Type':'application/json'}, body:JSON.stringify(body), signal:AbortSignal.timeout(5000) });
    if (!response.ok) throw new Error((await response.text()).trim());
}
async function preview(key: string, rule: BossSkillRule) {
    previewPending.value = true;
    try {
        if (rule.delays.some(d => !Number.isFinite(d) || d < 0 || d > 300)) throw new Error('延迟须为 0～300 秒。');
        const normalized = normalizeBossSkillRules({ [key]: rule })[key];
        await sendPreview({ key, rule: normalized, volume: props.volume, scalePercent: props.scalePercent });
        previewing.value = true; message.value = '预览使用当前设置；修改后请保存设定。';
        clearTimeout(previewTimer); previewTimer = setTimeout(() => { previewing.value = false; }, Math.max(...normalized.delays)*1000 + 3200);
    } catch (reason) { message.value = `预览失败：${String(reason)}`; }
    finally { previewPending.value = false; }
}
async function stopPreview() {
    clearTimeout(previewTimer);
    try { await sendPreview({ stop: true }); previewing.value = false; }
    catch (reason) { message.value = `停止预览失败：${String(reason)}`; }
}
onBeforeUnmount(() => { clearTimeout(previewTimer); if (previewing.value) void stopPreview(); });
</script>

<style scoped>
.boss-skill-settings { margin: 12px 0; padding: 12px; border: 1px solid var(--ui-theme-border); border-radius: 6px; }
p { font-size: 12px; margin: 8px 0; color: var(--ui-theme-muted); }
.selection, .row, label, header { display: flex; align-items: center; flex-wrap: wrap; gap: 8px; }
header { justify-content: space-between; margin-bottom: 10px; }
article { border-top: 1px solid var(--ui-theme-border); margin-top: 12px; padding-top: 12px; font-size: 12px; }
.row + .row { margin-top: 10px; }
input[type=number] { width: 76px; }
select { max-width: 290px; }
input, select, button { font: inherit; color: var(--ui-theme-text); }
input[type=number], select, button { background: var(--ui-theme-control); border: 1px solid var(--ui-theme-border); border-radius: 4px; padding: 4px 7px; }
button { cursor: pointer; } button:disabled { opacity: .5; cursor: default; }
.hint { color: var(--ui-theme-muted); }
.skill-help { margin: 8px 0 12px; padding: 2px 10px; border-left: 2px solid var(--ui-theme-border); }
.skill-help p { line-height: 1.6; }
.skill-help strong { color: var(--ui-theme-text); }
</style>
