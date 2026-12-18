<template>
 <div v-if="item.skillId === 10003 && (phase === 'effect' || phase === 'cast')" class="burst-popup score-notice" :style="{ width: dimensions.width + 'px', height: dimensions.height + 'px' }" :aria-label="item.label" role="status">
  <div class="burst-skill-icon">
   <img v-if="!iconFailed" src="/skill-icons/10003.png" alt="" @error="iconFailed = true" />
   <v-icon v-else icon="mdi-music" aria-hidden="true" />
  </div>
  <div class="score-values">
   <strong v-if="phase === 'effect'" class="score-percent" :class="{ 'score-long': item.name.length > 5 }">{{ item.name }}</strong>
   <strong v-if="item.scoreEstimateMs" class="score-time">{{ burstRemainingText(item.scoreEstimateMs, nowMs) }}<small>s</small></strong>
  </div>
 </div>
 <div v-else class="burst-popup" :class="[phase, { compact: item.compact, 'cooldown-group': cooldownGroup, 'power-effect-group': powerEffectGroup, urgent, 'timing-unknown': item.timingUnknown, vertical: item.orientation === 'vertical' }]" :style="{ '--burst-progress': progress, width: `${dimensions.width}px`, height: `${dimensions.height}px` }" :title="title" role="status">
  <div class="burst-skill-icon">
   <img v-if="!iconFailed && item.skillId" :src="`/skill-icons/${item.skillId}.png`" :alt="t(skillName)" @error="iconFailed = true" />
   <v-icon v-else icon="mdi-flash" aria-hidden="true" />
   <v-icon v-if="!item.compact" class="burst-phase-icon" :icon="phase === 'ready' ? 'mdi-check-circle' : phase === 'effect' ? 'mdi-lightning-bolt-circle' : 'mdi-alert-decagram'" aria-hidden="true" />
  </div>
  <template v-if="powerEffectGroup">
   <div class="burst-status"><span>{{ t('正在生效') }}</span></div>
   <div class="burst-roster burst-effect-roster">
    <div v-for="actor in effectActors" :key="actor.actorId" class="burst-player-row burst-effect-player" :title="actor.actorName + ' · ' + actor.actorId"><strong>{{ actor.actorName || actor.actorId }}</strong><b>{{ burstRemainingText(actor.endsAtMs, nowMs) }}s</b></div>
   </div>
  </template>
  <div v-else-if="cooldownGroup" class="burst-roster">
   <div v-for="actor in readyActors" :key="actor.actorId" class="burst-player-row ready-player" :title="actor.actorName"><strong>{{ actor.actorName }}</strong><span>{{ t('已就绪') }}</span></div>
   <template v-if="phase !== 'ready'">
    <div class="burst-player-row" :title="item.actorName"><strong>{{ item.actorName || t('未知使用者') }}</strong><span v-if="item.timingUnknown">{{ t('未观测') }}</span><b v-else-if="item.compact">{{ remainingText }}s</b><span v-else>{{ t(item.nextReadySoon ? '即将就绪' : '冷却中') }}</span></div>
    <b v-if="!item.compact && !item.timingUnknown" class="burst-large-countdown">{{ remainingText }}s</b>
   </template>
  </div>
  <template v-else>
   <div class="burst-identity"><strong>{{ item.actorName || t('未知使用者') }}</strong></div>
   <div class="burst-status"><span>{{ t(phaseLabel) }}</span><b v-if="phase !== 'ready' && !item.timingUnknown">{{ remainingText }}s</b></div>
  </template>
  <div v-if="!item.compact && !powerEffectGroup" class="burst-progress" aria-hidden="true"><span /></div>
 </div>
</template>
<script setup lang="ts">
import { burstPopupDimensions, isBurstCooldownGroup, isBurstPowerEffectGroup, visibleBurstEffectActors, burstRemainingText } from "@/burstReminderView";
import { computed, ref, watch } from 'vue';
import type { BossMechanicOverlayItem } from '@/skillCooldown';
const props = withDefaults(defineProps<{ item: BossMechanicOverlayItem; nowMs: number; translate?: (value: string) => string }>(), { translate: (value: string) => value });
const t = (value: string) => props.translate(value);
const iconFailed = ref(false);
watch(() => props.item.skillId, () => { iconFailed.value = false; });
const phase = computed(() => props.item.phase || (props.item.hideCountdown ? 'ready' : 'cast'));
const cooldownGroup = computed(() => isBurstCooldownGroup(props.item));
const powerEffectGroup = computed(() => isBurstPowerEffectGroup(props.item));
const effectActors = computed(() => visibleBurstEffectActors(props.item, props.nowMs));
const dimensions = computed(() => burstPopupDimensions(props.item));
const readyActors = computed(() => props.item.readyActors?.length ? props.item.readyActors : phase.value === 'ready' ? [{ actorId: props.item.actorId || 'ready', actorName: props.item.actorName || t('未知使用者') }] : []);
const phaseLabel = computed(() => props.item.timingUnknown && phase.value === 'cooldown' ? '未观测' : phase.value === 'cooldown' ? (props.item.compact ? '冷却中' : '即将就绪') : phase.value === 'ready' ? '已就绪' : phase.value === 'effect' ? '正在生效' : '正在吟唱');
const remaining = computed(() => Math.max(0, props.item.endsAtMs - props.nowMs) / 1000);
const urgent = computed(() => phase.value === 'cast' && remaining.value <= 1);
const remainingText = computed(() => burstRemainingText(props.item.endsAtMs, props.nowMs));
const progress = computed(() => String(Math.min(1, Math.max(0, (props.item.endsAtMs - props.nowMs) / Math.max(1, props.item.endsAtMs - props.item.startedAtMs)))));
const skillName = computed(() => props.item.skillName || (props.item.skillId === 58014 ? '万钧之力' : props.item.skillId === 59005 ? '崩坏波动' : props.item.name));
const title = computed(() => `${t(skillName.value)} · ${powerEffectGroup.value ? effectActors.value.map(actor => actor.actorName || actor.actorId).join('、') : props.item.actorName || ''} · ${t(phaseLabel.value)}${props.item.timingUnknown ? ' · ' + t('已确认状态，未收到持续时间') : ''}`);
</script>
<style scoped>
.burst-popup { --burst-accent: #edb965; position: relative; box-sizing: border-box; display: flex; flex-direction: column; align-items: center; width: 112px; height: 112px; padding: 7px 5px 10px; overflow: hidden; color: #f8f4e9; background: linear-gradient(145deg, #29271ef5, #11181bf5); border: 1px solid #9e8050; border-radius: 5px; box-shadow: 0 2px 8px #0007; font-family: "Microsoft YaHei UI", "Microsoft YaHei", sans-serif; transform: scale(var(--boss-mechanic-scale, 1)); transform-origin: left top; }
.burst-skill-icon { position: relative; flex-shrink: 0; display: grid; place-items: center; width: 40px; height: 40px; padding: 2px; box-sizing: border-box; border: 1px solid var(--burst-accent); border-radius: 3px; background: #101519; }
.burst-skill-icon img { width: 100%; height: 100%; object-fit: contain; }
.burst-skill-icon > .v-icon { color: var(--burst-accent); font-size: 26px; }
.burst-skill-icon > .burst-phase-icon { position: absolute; right: -7px; top: -4px; font-size: 15px; color: var(--burst-accent); background: #17201d; border-radius: 50%; }
.burst-identity { width: 100%; margin-top: 5px; text-align: center; }
.burst-identity strong { display: block; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-size: 12px; line-height: 15px; font-weight: 600; }
.burst-identity small { display: block; font-size: 8px; line-height: 11px; color: #b9bbb2; white-space: nowrap; font-variant-numeric: tabular-nums; }
.burst-status { display: flex; align-items: baseline; justify-content: center; gap: 4px; width: 100%; margin-top: 4px; color: var(--burst-accent); font-size: 11px; line-height: 15px; white-space: nowrap; }
.burst-status b { font-weight: 650; font-variant-numeric: tabular-nums; }
.burst-progress { position: absolute; right: 7px; bottom: 5px; left: 7px; height: 3px; overflow: hidden; border-radius: 2px; background: #ffffff19; }
.burst-progress > span { display: block; width: 100%; height: 100%; background: var(--burst-accent); transform: scaleX(var(--burst-progress)); transform-origin: left center; }
.burst-popup.effect { --burst-accent: #89d1dc; border-color: #567f89; }
.burst-popup.ready { --burst-accent: #a6d797; border-color: #69875f; }
.burst-popup.urgent { --burst-accent: #ff8877; border-color: #b76e5f; }
.urgent .burst-phase-icon { animation: burst-pulse .7s ease-in-out infinite alternate; }
.vertical .burst-progress { top: 7px; bottom: 7px; left: auto; right: 3px; width: 3px; height: auto; }
.vertical .burst-progress > span { transform: scaleY(var(--burst-progress)); transform-origin: center bottom; }
.timing-unknown .burst-progress > span { transform: none; opacity: .45; }
@keyframes burst-pulse { from { opacity: .65; } to { opacity: 1; filter: drop-shadow(0 0 3px #ff887788); } }
@media (prefers-reduced-motion: reduce) { .urgent .burst-phase-icon { animation: none; } }
.burst-popup.compact { gap: 0; padding: 7px 5px 10px; }
.cooldown-group .burst-skill-icon { width: 32px; height: 32px; }
.burst-roster { display: flex; flex-direction: column; align-items: center; width: 100%; min-width: 0; margin-top: 4px; }
.burst-player-row { display: flex; align-items: center; justify-content: center; gap: 4px; width: 100%; height: 16px; line-height: 16px; font-size: 12px; color: var(--burst-accent); white-space: nowrap; }
.burst-player-row strong { min-width: 0; overflow: hidden; text-overflow: ellipsis; font-weight: 600; color: #f8f4e9; }
.burst-player-row span, .burst-player-row b { flex-shrink: 0; font-variant-numeric: tabular-nums; }
.ready-player span { color: #a6d797; }
.burst-large-countdown { display: block; font-size: 22px; line-height: 24px; color: var(--burst-accent); font-variant-numeric: tabular-nums; }
.power-effect-group .burst-status { flex-shrink: 0; }
.burst-effect-roster { flex-shrink: 0; padding: 0 3px; box-sizing: border-box; }
.burst-effect-player { height: 18px; line-height: 18px; justify-content: space-between; }
.burst-effect-player b { font-size: 11px; font-weight: 600; }
.burst-popup.score-notice { flex: none; flex-direction: row; gap: 5px; padding: 4px 6px 4px 9px; border-color: #c09b5b; background: #181f22f6; }
.score-values { flex: 1; min-width: 0; display: grid; align-content: center; text-align: center; font-variant-numeric: tabular-nums; white-space: nowrap; }
.score-values strong { line-height: 32px; font-weight: 700; }
.score-percent { font-size: 23px; color: #ffd179; }
.score-percent.score-long { font-size: 19px; }
.score-time { font-size: 26px; color: #89dec9; }
.score-time:only-child { font-size: 29px; }
.score-time small { margin-left: 1px; font-size: 17px; }
</style>
