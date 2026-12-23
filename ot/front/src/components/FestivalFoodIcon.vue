<template>
    <div class="festival-hud" :class="{ starving: stage === 4, hours: seconds > 3599 }" :style="{ '--food-tint': foodStages[stage].color }"
         :title="foodStages[stage].name" :aria-label="foodStages[stage].name + ' · ' + clock + (callout?.bite ? ' · 再吃一口' : '') + (echoText ? ' · ' + echoText : '')">
        <FestivalFoodSprite :key="stage" :stage="stage" />
        <div v-if="callout" class="food-callout">
            <b v-if="callout.bite">再吃一口</b>
            <span v-if="echoText">{{ echoText }}</span>
        </div>
        <span>{{ clock }}</span>
    </div>
</template>

<script setup lang="ts">
import { computed } from "vue";
import { foodClock, foodStage, foodStages, type FoodCallout } from "@/festivalFood";
import FestivalFoodSprite from "./FestivalFoodSprite.vue";

const props = defineProps<{ seconds: number; total: number; estimated?: boolean; callout?: FoodCallout }>();
const echoText = computed(() => {
    const seconds = props.callout?.echo;
    if (seconds === undefined) return "";
    return seconds ? "回音 +" + foodClock(seconds) : "回音未知";
});
const clock = computed(() => (props.estimated ? "≈" : "") + foodClock(props.seconds));
const stage = computed(() => foodStage(props.seconds, props.total));
</script>

<style scoped>
.food-callout {
    position: absolute; left: 79px; top: 39px; transform: translateY(-50%);
    box-sizing: border-box; width: 94px; display: grid; gap: 2px; padding: 5px 2px;
    border-radius: 7px; background: #211c18f5; border: 1px solid #e9c47d99;
    font: 600 13px/17px "Segoe UI", "Microsoft YaHei", sans-serif;
    text-align: center; white-space: nowrap; color: #ffe4ad;
}
.food-callout::before {
    content: ""; position: absolute; left: -5px; top: calc(50% - 4px);
    width: 7px; height: 7px; background: #211c18; transform: rotate(45deg);
    border: solid #e9c47d99; border-width: 0 0 1px 1px;
}
.food-callout span { color: #ace6b8; font-variant-numeric: tabular-nums; letter-spacing: .3px; }
.festival-hud {
    position: relative;
    display: flex; flex-direction: column; align-items: center; width: 76px; height: 94px;
    transform: scale(var(--effect-timer-scale, 1)); transform-origin: left top;
    filter: drop-shadow(0 2px 2px #130b0880);
}
.festival-hud .food-sprite { flex: none; height: 76px; width: 76px; animation: meal-arrival .28s ease-out; }
.festival-hud > span:last-child {
    margin-top: -3px; padding: 0 7px; height: 20px; min-width: 51px; box-sizing: border-box;
    border: 1px solid color-mix(in srgb, var(--food-tint) 56%, transparent);
    border-radius: 10px; color: var(--food-tint); background: #17131bed;
    font: bold 14px/18px "Segoe UI", sans-serif; font-variant-numeric: tabular-nums;
    text-align: center; text-shadow: 0 1px 2px #000; letter-spacing: .3px;
}
.hours > span:last-child { font-size: 12px; padding: 0 5px; letter-spacing: 0; }
.starving > span:last-child { color: #fff4db; background: #8b291ceb; animation: meal-warning 1.6s ease-in-out infinite; }
@keyframes meal-arrival { from { opacity: .5; transform: translateY(3px); } 60% { transform: translateY(-2px); } }
@keyframes meal-warning { 50% { box-shadow: 0 0 7px #ff793888; } }
@media (prefers-reduced-motion: reduce) { .festival-hud .food-sprite, .starving > span:last-child { animation: none; } }
</style>
