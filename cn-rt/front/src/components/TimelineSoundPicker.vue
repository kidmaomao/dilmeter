<template>
    <div class="timeline-sound-picker" :data-cue="cue">
        <label>{{ label }}
            <select class="reminder-sound-select" :value="choice.soundMode" :aria-label="skill.name + label" @change="select">
                <option value="auto">{{ t(skill.cd <= audio.quietSeconds ? "自动（静音）" : "自动（跟随动作）") }}</option>
                <option value="default">{{ t("默认提示音") }}</option>
                <option value="none">{{ t("不提示") }}</option>
                <option value="custom">{{ t("自定义音效") }}</option>
                <option v-for="key in timelineTones" :key="key" :value="key">{{ t(tones[key]) }}</option>
            </select>
        </label>
        <label v-if="cue==='readySound' && !timelineChargeKind(skill.id) && choice.soundMode!=='none'">{{ t("提前") }}
            <input type="number" :value="skill.readyLead" min="0" :max="maxLead" step=".1"
                :aria-label="skill.name+t('提前提醒秒数')" @change="leadChanged" />{{ t("秒") }}
        </label>
        <template v-if="choice.soundMode==='custom'">
            <label class="buff-alert-file-picker" :title="choice.customSoundName">
                <input type="file" accept=".mp3,.wav,audio/mpeg,audio/wav,audio/x-wav"
                    :aria-label="skill.name+label+t('选择音频')" :disabled="uploading" @change="upload" />
                <span>{{ uploading ? t("保存中…") : choice.customSoundName || t("选择 MP3 / WAV") }}</span>
            </label>
            <button type="button" class="local-tts-open" :disabled="uploading" @click="dialog=true">
                <v-icon icon="mdi-account-voice" size="13" />{{ t("语音制作") }}
            </button>
        </template>
        <button v-if="choice.soundMode!=='none' && (choice.soundMode!=='auto'||skill.cd>audio.quietSeconds)"
            type="button" class="buff-alert-preview" :aria-label="skill.name+label+t('试听')"
            :disabled="!timelineAudible(choice,skill.cd,audio) || uploading || playing" @click="preview(choice)">{{ t("试听") }}</button>
        <span v-if="error" role="alert">{{ error }}</span>
        <SpeechMakerDialog v-if="dialog" v-model="dialog" :target-label="skill.name+' · '+label"
            :initial-text="skill.name+message" :translate="t" @generated="useSound" />
    </div>
</template>

<script setup lang="ts">
import { computed, ref } from "vue";
import SpeechMakerDialog from "./SpeechMakerDialog.vue";
import { timelineAudible, timelineChargeKind, timelineTones, type TimelineAudio, type TimelineSkill, type TimelineSoundKey,
    type TimelineSoundChoice, type TimelineSoundMode } from "@/timelineReminder";

const props = defineProps<{ skill: TimelineSkill; cue: TimelineSoundKey; audio: TimelineAudio; translate:(s:string)=>string }>();
const emit = defineEmits<{ change: []; }>();
const t = (value:string) => props.translate(value);
const dialog = ref(false), uploading = ref(false), playing = ref(false), error = ref("");
const tones = {glide:"过卡",tap:"连按",finish:"收招",ready:"预告",recall:"待补",bloom:"绽放",harp:"双音拨弦"};
const labels = {castSound:"施放音效",readySound:"完成音效",warnSound:"待补音效",renewSound:"续期音效"};
const defaults = {castSound:"glide",readySound:"ready",warnSound:"recall",renewSound:"bloom"} as const;
const label = computed(() => t(props.cue === "readySound" && timelineChargeKind(props.skill.id) ? "就绪音效" : labels[props.cue]));
const choice = computed(() => props.skill[props.cue]);
const maxLead = computed(() => Math.round(Math.max(0,Math.min(60,props.skill.cd-.1))*10)/10);
const message = computed(() => t({
    castSound:"已施放", readySound:props.skill.readyLead>0?"即将就绪":"可以使用了",
    warnSound:"即将失效", renewSound:"已续期",
}[props.cue]));
function leadChanged(e:Event) {
    props.skill.readyLead=Math.min(maxLead.value,Math.max(0,(e.target as HTMLInputElement).valueAsNumber || 0));
    emit("change");
}
function select(e:Event) {
    error.value="";
    choice.value.soundMode=(e.target as HTMLSelectElement).value as TimelineSoundMode;
    emit("change");
}
async function preview(selected:TimelineSoundChoice) {
    if (!timelineAudible(selected,props.skill.cd,props.audio) || playing.value) return;
    const tone=selected.soundMode==="auto" ? defaults[props.cue] : selected.soundMode;
    playing.value=true;
    error.value="";
    try {
        const response=await fetch("/api/buff_sound",{
            method:"POST",headers:{"Content-Type":"application/json"},
            body:JSON.stringify({kind:"timeline-"+tone,soundId:selected.customSoundId,volume:props.audio.volume}),
        });
        if(!response.ok) throw new Error();
    } catch { error.value=t("音效播放失败，请检查文件和播放设备。"); }
    finally { playing.value=false; }
}
function useSound(sound:{soundId:string; displayName:string}) {
    if (!/^[0-9a-f]{64}$/.test(sound.soundId)) {
        error.value=t("未能保存音效，请重试。");
        return;
    }
    const selected:TimelineSoundChoice={soundMode:"custom",customSoundId:sound.soundId,customSoundName:sound.displayName};
    props.skill[props.cue]=selected;
    emit("change");
    void preview(selected);
}
async function upload(event:Event) {
    const input=event.target as HTMLInputElement;
    const file=input.files?.[0];
    input.value="";
    if(!file)return;
    if(!/\.(mp3|wav)$/i.test(file.name) || file.size<=0 || file.size>10*1024*1024) {
        error.value=t("请选择不超过 10 MB 的 MP3 或 WAV 文件。");return;
    }
    const body=new FormData();
    body.append("file",file,file.name);
    error.value=""; uploading.value=true;
    const target=props.skill;
    try {
        const response=await fetch("/api/buff_sound/upload",{method:"POST",body});
        if(!response.ok)throw new Error();
        const saved=await response.json();
        if(target===props.skill && choice.value.soundMode==="custom")
            useSound({soundId:saved.soundId,displayName:saved.displayName||file.name});
    } catch { error.value=t("音效保存失败，请重新选择文件。"); }
    finally { uploading.value=false; }
}
</script>

<style scoped>
.timeline-sound-picker, label, button { display:inline-flex; align-items:center; gap:6px; min-width:0; }
.timeline-sound-picker { flex-wrap:wrap; max-width:100%; color:var(--ui-theme-muted); font-size:12px; }
label,button { white-space:nowrap; }
select, button, .buff-alert-file-picker, input[type=number] {
    height:27px; padding:0 7px; min-width:0; border:1px solid var(--ui-theme-border); border-radius:5px;
    color:var(--ui-theme-text); background:var(--ui-theme-control); box-sizing:border-box;
}
select { appearance:auto; width:137px; }
input[type=number] { width:64px; }
button:enabled,.buff-alert-file-picker,select { cursor:pointer; }
button:disabled { opacity:.45; }
button:enabled:hover,.buff-alert-file-picker:hover,.local-tts-open {
    color:var(--ui-theme-accent-text); border-color:var(--ui-color-accent); background:var(--ui-theme-selection-soft);
}
.buff-alert-file-picker {position:relative;max-width:168px;overflow:hidden;user-select:none;}
.buff-alert-file-picker input {position:absolute;inset:0;z-index:1;width:100%;height:100%;opacity:0;cursor:pointer;margin:0;}
.buff-alert-file-picker span {pointer-events:none;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;}
.buff-alert-file-picker:focus-within,:is(input,select,button):focus-visible {outline:2px solid var(--ui-color-accent);outline-offset:1px;}
[role=alert] {color:var(--ui-theme-danger);}
</style>
