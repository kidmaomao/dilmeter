<template>
    <section class="food-settings" :aria-label="t('辦桌料理提醒')">
        <header>
            <strong><v-icon icon="mdi-food-turkey" size="19" />{{ t("辦桌料理") }}</strong>
            <label><input type="checkbox" :checked="config.enabled" @change="edit({ enabled: !config.enabled })" />{{ t("启用提醒") }}</label>
            <button type="button" class="cycle" @click="emit('preview', -1)">
                <v-icon icon="mdi-play-outline" size="17" />{{ t("连播五种表情") }}
            </button>
        </header>
        <div class="food-options">
            <label>{{ t("计时方式") }}
                <select :value="!config.manual ? -1 : custom ? 0 : config.minutes" @change="selectDuration(valueOf($event))">
                    <option :value="-1">{{ t("自动识别") }}</option>
                    <option :value="20">{{ t("固定 · 20 分钟") }}</option>
                    <option :value="30">{{ t("固定 · 30 分钟") }}</option>
                    <option :value="40">{{ t("固定 · 40 分钟") }}</option>
                    <option :value="0">{{ t("自定义") }}</option>
                </select>
            </label>
            <label v-if="custom"><input class="food-minutes" :aria-label="t('自定义时长（分钟）')" type="number" min="5" max="1440"
                    :value="config.minutes" @change="edit({ minutes: valueOf($event) })" />{{ t("分钟") }}</label>
            <div class="position">
                {{ t("坐标") }}
                <label>X<input :value="config.x" type="number" min="-32000" max="32000" @change="edit({ x: valueOf($event) })" /></label>
                <label>Y<input :value="config.y" type="number" min="-32000" max="32000" @change="edit({ y: valueOf($event) })" /></label>
            </div>
            <label>{{ t("大小") }}<input type="number" :value="config.scalePercent" min="50" max="200" step="5" @change="edit({ scalePercent: valueOf($event) })" />%</label>
        </div>
        <div v-if="!config.manual" class="food-help">
            <div>
                <b>{{ t("放置人") }}</b>
                <span>{{ t("启动软件后、摆桌前，请切换一次装备或回音石，再换回要用的配置，以便读取回音加成。") }}</span>
            </div>
            <div>
                <b>{{ t("吃饭人") }}</b>
                <span>{{ t("第一口暂按 30 分钟估算。看到「再吃一口」时，请再吃同一桌，确认普通 20 分钟或高级 30 分钟。") }}</span>
            </div>
            <div class="food-echo-row">
                <label>{{ t("回音参考") }}<input class="food-echo" type="number" min="0" max="600" step="1"
                    :aria-label="t('回音参考（秒）')" :value="config.echoSeconds || ''" :placeholder="t('选填')"
                    @change="setEcho($event)" />{{ t("秒") }}</label>
                <span>{{ t("未识别回音时，仅在气泡中提示，不计入倒计时。最多 600 秒。") }}</span>
                <strong v-if="config.echoSeconds" class="food-echo-note">{{ t("回音") }} +{{ foodClock(config.echoSeconds) }}</strong>
                <button type="button" class="food-first" @click="emit('preview', -2)">{{ t("预览第一口") }}</button>
            </div>
        </div>
        <div class="food-stages" :aria-label="t('点击表情预览')">
            <button type="button" v-for="(stage, index) in foodStages" :key="stage.name"
                    :aria-label="t('预览') + t(stage.name)" @click="emit('preview', index)">
                <FestivalFoodSprite :stage="index" />
                <b>{{ t(stage.name) }}</b>
                <span>{{ foodClock(thresholds[index]) }} – {{ foodClock(thresholds[index + 1] || 0) }}</span>
            </button>
        </div>
        <p>{{ t("重吃后重新计时。≈ 表示估算，收到游戏的临期提示后会校准到最后 1 分钟。请保持「显示 Buff/技能」开启。") }}</p>
        <p>{{ t("预览时长") }} {{ foodClock(total) }} · {{ t("剩余超过 30 分钟时一直显示吃饱的表情。") }}</p>
    </section>
</template>

<script setup lang="ts">
import { computed } from "vue";
import FestivalFoodSprite from "./FestivalFoodSprite.vue";
import { foodClock, foodPreviewSeconds, foodStages, foodThresholds } from "@/festivalFood";
import { normalizeFestivalFood, type FestivalFoodSettings } from "@/effectTimer";

import { gameUiText as t } from "@/gameTerms";
const props = defineProps<{ config: FestivalFoodSettings }>();
const emit = defineEmits<{ change: [config: FestivalFoodSettings]; preview: [index: number] }>();
const custom = computed(() => props.config.manual && ![20, 30, 40].includes(props.config.minutes));
function selectDuration(value: number) {
    edit(value === -1 ? { manual: false, minutes: 30 } : { manual: true, minutes: value || 45 });
}
const total = computed(() => foodPreviewSeconds(props.config));
const thresholds = computed(() => foodThresholds(total.value / 60));
function setEcho(event: Event) {
    const input = event.target as HTMLInputElement;
    const echoSeconds = Math.min(600, Math.max(0, Math.round(Number(input.value) || 0)));
    input.value = echoSeconds ? String(echoSeconds) : "";
    edit({ echoSeconds });
}
function valueOf(event: Event) { return Number((event.target as HTMLInputElement | HTMLSelectElement).value); }
function edit(changes: Partial<FestivalFoodSettings>) {
    emit("change", normalizeFestivalFood({ ...props.config, ...changes }));
}
</script>

<style scoped>
.food-settings { padding: 14px 0; color: var(--ui-theme-text); font-size: 13px; }
.food-settings header, .food-options, .position, .food-settings label, .food-settings strong, .cycle {
    display: flex; align-items: center; gap: 6px;
}
.food-settings header, .food-options { flex-wrap: wrap; gap: 10px 20px; }
.food-settings strong { font-size: 15px; }
.food-settings .cycle { margin-left: auto; padding: 0 10px 0 6px; }
.food-settings button, .food-settings input[type=number], .food-settings select {
    color: inherit; box-sizing: border-box; border: 1px solid var(--ui-theme-border);
    border-radius: 5px; height: 30px; background: var(--ui-theme-control);
    font: inherit; padding: 0 7px;
}
.food-settings input[type=number] { width: 76px; }
.food-settings input[type=checkbox] { accent-color: var(--ui-color-accent); width: 16px; height: 16px; }
.food-settings select { padding-right: 24px; appearance: auto; }
.food-settings button { cursor: pointer; }
.food-options { margin: 14px 0; }
.food-help {
    display: grid; gap: 9px; margin: 0 0 14px; padding: 12px 14px;
    border: 1px solid var(--ui-theme-border); border-radius: 7px; background: var(--ui-theme-raised);
}
.food-help > div { display: flex; align-items: baseline; gap: 6px 12px; }
.food-help > div > b { min-width: 3em; white-space: nowrap; font-weight: 600; }
.food-help > div > span { color: var(--ui-theme-muted); line-height: 1.55; }
.food-help .food-echo-row {
    flex-wrap: wrap; align-items: center; border-top: 1px solid var(--ui-theme-border); padding-top: 9px;
}
.food-help .food-echo-note { font-weight: 600; font-variant-numeric: tabular-nums; }
.food-first { margin-left: auto; }
.food-settings .food-echo:focus-visible { outline: 2px solid var(--ui-color-accent); }
.food-stages {
    display: grid; grid-template-columns: repeat(5,minmax(100px,1fr)); overflow-x: auto;
    background: var(--ui-theme-raised); border: 1px solid var(--ui-theme-border); border-radius: 7px;
}
.food-stages button {
    display: flex; flex-direction: column; align-items: center; height: auto; gap: 3px;
    padding: 14px 2px 12px; border: 0; border-radius: 0; background: transparent;
}
.food-stages button + button { border-left: 1px solid var(--ui-theme-border); }
.food-settings button:hover, .food-settings button:focus-visible { background: var(--ui-theme-selection-soft); }
.food-stages button:focus-visible { outline-offset: -2px; }
.food-stages .food-sprite { width: 78px; height: 78px; margin-bottom: 4px; filter: drop-shadow(0 2px 2px #1e17172b); }
.food-stages span:last-child, .food-settings p { font-size: 12px; color: var(--ui-theme-muted); font-variant-numeric: tabular-nums; }
.food-settings p { margin: 10px 0 0; line-height: 1.55; }
.food-settings p + p { margin-top: 3px; }
</style>
