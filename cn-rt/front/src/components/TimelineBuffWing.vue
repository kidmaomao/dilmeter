<template>
    <svg class="buff-wing" :class="{ left, renewing, warning }" viewBox="0 0 56 36" aria-hidden="true"
        fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round">
        <g class="motif">
            <g v-if="kind==='song'">
                <path d="M1 21Q21 24 51 6Q25 28 1 21M3 22Q20 27 47 16Q23 31 3 22M6 24Q20 29 39 25Q25 33 6 24" fill="currentColor" fill-opacity=".14"/>
                <g class="spark music" stroke-width="1.5">
                    <path d="M21 15V5L31 3V13M21 8L31 6"/>
                    <ellipse cx="19" cy="15.5" rx="2.6" ry="2" fill="currentColor"/><ellipse cx="29" cy="13.5" rx="2.6" ry="2" fill="currentColor"/>
                </g>
            </g>
            <g v-else-if="kind==='bow'">
                <path d="M5 24Q11 12 28 10L24 14L33 9L51 6Q47 13 40 16L34 16L38 18Q22 26 5 24Z" fill="currentColor" fill-opacity=".22"/>
                <path d="M1 26Q26 18 48 8M19 18L24 12M27 16L36 10M20 20L30 20M9 29L43 23M39 21L44 23L40 26"/>
                <path class="spark" d="M43 10L53 6L48 13L48 9Z" fill="currentColor"/>
            </g>
            <g v-else-if="kind==='mage'">
                <path d="M0 18H13M43 18H54M5 15L9 18L5 21L1 18Z"/>
                <g class="rune">
                    <circle cx="28" cy="18" r="14"/><circle cx="28" cy="18" r="11" stroke-dasharray="1.5 2"/>
                    <path d="M28 5L39 24H17ZM28 31L17 12H39Z" fill="currentColor" fill-opacity=".14"/>
                    <path d="M28 2V6M28 30V34M12 18H16M40 18H44"/>
                </g>
                <path class="spark" d="M28 12L31 18L28 24L25 18Z" fill="currentColor"/>
            </g>
            <g v-else-if="kind==='armor'">
                <path d="M1 13L5 18L1 23M6 10L11 18L6 26M12 7L17 18L12 29" stroke-width="2"/>
                <path d="M32 3L45 9L43 22Q40 29 32 33Q24 29 21 22L19 9Z" stroke-width="1.5" fill="currentColor" fill-opacity=".18"/>
                <path d="M32 7L41 11L40 21L32 29L24 21L23 11Z"/>
                <path class="spark" d="M32 10L34 16L39 18L34 20L32 26L30 20L25 18L30 16Z" fill="currentColor"/>
            </g>
        </g>
    </svg>
</template>
<script setup lang="ts">
import type { TimelineBuffStyle } from "@/timelineReminder";
defineProps<{ kind: TimelineBuffStyle; left: boolean; renewing: boolean; warning: boolean }>();
</script>
<style scoped>
.buff-wing { width:48px; min-width:22px; max-height:35px; flex:0 1 48px; opacity:.75; overflow:visible;
    filter:drop-shadow(0 1px 1px #070d1c); pointer-events:none; }
.left { transform:scaleX(-1); }
.left .music { transform:translate(50px) scaleX(-1); }
.motif { transform-origin:0 18px; transform:scale(.84); }
.warning,.renewing { opacity:1; filter:drop-shadow(0 0 2px currentColor) drop-shadow(0 1px 1px #111); }
.warning .motif { animation:gather 1s ease-in-out 3; }
.renewing .motif { animation:spread 1.1s cubic-bezier(.22,.75,.3,1) both; }
.renewing .rune,.warning .rune { transform-origin:28px 18px; animation:spin 1.1s ease-out; }
.warning .rune { animation-direction:reverse; }
.renewing .spark { animation:shine .95s ease-out; }
@keyframes gather { 0%,100% { transform:scale(.84); } 25% { transform:scale(1.06); } 80% { transform:scale(.56,.8);opacity:.6; } }
@keyframes spread { from { transform:scale(.32,.52);opacity:.2; } 37% { transform:scale(1.12,1.03);opacity:1; } to {transform:scale(.84);} }
@keyframes spin { from { transform:rotate(-150deg); } to { transform:rotate(0deg); } }
@keyframes shine { from {opacity:.1;translate:0 5px;} 55% {color:white;translate:0 -1px;} to {opacity:1;translate:0 0;} }
@media (prefers-reduced-motion:reduce) { .buff-wing * { animation:none!important; } }
</style>
