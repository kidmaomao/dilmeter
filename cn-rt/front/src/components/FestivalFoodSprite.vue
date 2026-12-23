<template>
    <span class="food-sprite" role="img" :aria-label="pose.name">
        <svg :viewBox="[pose.left, 110, width, 520].join(' ')" :style="{ width: (width / 520 * 100) + '%' }"
            xmlns="http://www.w3.org/2000/svg" preserveAspectRatio="none" aria-hidden="true">
            <image href="/festival-food.png" width="2172" height="724" />
        </svg>
    </span>
</template>

<script setup lang="ts">
import { computed } from "vue";
import { foodStages } from "@/festivalFood";

const props = defineProps<{ stage: number }>();
const pose = computed(() => foodStages[props.stage] ?? foodStages[0]);
const width = computed(() => pose.value.right - pose.value.left);
</script>

<style scoped>
.food-sprite { display: inline-flex; justify-content: center; align-items: center; aspect-ratio: 1; }
.food-sprite svg { height: 100%; overflow: hidden; display: block; }
</style>
