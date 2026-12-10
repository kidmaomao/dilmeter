<template>
    <v-dialog v-model="open" attach=".main-dilmeter-app" max-width="480" :aria-label="t(title)" :persistent="saving">
        <template #activator="{ props: activator }">
            <button
                v-bind="activator"
                type="button"
                class="update-check-button cn149-mode-trigger"
                :title="t('伤害来源')"
            >
                <v-icon icon="mdi-tune-variant" size="14" />
                {{ t('伤害来源') }}
                <span v-if="setting" class="cn149-mode-current">{{ t(setting.mode === 'estimate' ? '估算' : '原始') }}</span>
            </button>
        </template>

        <v-card class="cn149-mode-dialog">
            <v-card-title>{{ t(title) }}</v-card-title>
            <v-card-text>
                <template v-if="step === 'source'">
                    <div v-if="setting" class="cn149-mode-options">
                        <button
                            type="button"
                            class="cn149-mode-option"
                            :aria-pressed="setting.mode === 'estimate'"
                            :disabled="saving"
                            @click="saveMode('estimate')"
                        >
                            <strong>{{ t('扣血估算') }}</strong>
                            <span>{{ t('锁血、溢伤、合并命中或缺少血量更新时，估算可能少计或漏计。') }}</span>
                        </button>
                        <button
                            type="button"
                            class="cn149-mode-option"
                            :aria-pressed="setting.mode === 'raw'"
                            :disabled="saving"
                            @click="step = 'risk'; error = ''"
                        >
                            <strong>{{ t('原始伤害') }}</strong>
                            <span>{{ t('直接读取服务器记录的伤害。') }}</span>
                        </button>
                    </div>
                    <v-progress-linear v-else-if="loading" indeterminate :aria-label="t('正在读取伤害来源')" />
                    <v-btn v-if="error && !setting" variant="text" @click="load">{{ t('重试') }}</v-btn>
                </template>
                <p v-else-if="step === 'risk'">
                    {{ t('原始伤害功能会解码游戏数据。请先确认游戏运营方的使用规则，继续即表示你已了解并愿意自行承担使用风险。') }}
                </p>
                <form v-else id="cn149-activation-form" class="cn149-activation-form" @submit.prevent="saveMode('raw')">
                    <div class="cn149-device-code">
                        <p>{{ t('把设备码发给作者，再粘贴收到的激活码。') }}</p>
                        <v-btn v-if="deviceCode" type="button" size="small" variant="outlined" @click="copyDeviceCode">
                            {{ t(deviceCodeCopied ? '已复制' : '复制设备码') }}
                        </v-btn>
                        <v-btn v-else type="button" size="small" variant="outlined" :loading="deviceLoading" @click="openActivation">
                            {{ t('读取设备码') }}
                        </v-btn>
                    </div>
                    <code v-if="deviceCodeManual" class="cn149-device-code-manual">{{ deviceCode }}</code>
                    <v-textarea
                        v-model="activation"
                        :label="t('激活码')"
                        variant="outlined"
                        density="compact"
                        rows="2"
                        no-resize
                        autofocus
                        hide-details
                        :disabled="saving"
                        :maxlength="192"
                        autocomplete="off"
                        spellcheck="false"
                    />
                </form>
                <p v-if="error" class="cn149-mode-error" role="alert">{{ t(error) }}</p>
            </v-card-text>
            <v-card-actions>
                <v-spacer />
                <v-btn v-if="step !== 'source'" :disabled="saving" @click="resetForm">{{ t('返回') }}</v-btn>
                <v-btn v-if="step === 'source'" :disabled="saving" @click="open = false">{{ t('关闭') }}</v-btn>
                <v-btn v-else-if="step === 'risk'" color="primary" @click="openActivation">
                    {{ t('我已了解并自行承担风险') }}
                </v-btn>
                <v-btn
                    v-else
                    color="primary"
                    type="submit"
                    form="cn149-activation-form"
                    :loading="saving"
                    :disabled="!activation.trim() || !deviceCode"
                >
                    {{ t('启用原始伤害') }}
                </v-btn>
            </v-card-actions>
        </v-card>
    </v-dialog>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue';

type DamageMode = 'estimate' | 'raw';
type DamageModeSetting = { mode: DamageMode };
const props = defineProps<{ translate?: (text: string) => string }>();

const open = ref(false);
const step = ref<'source' | 'risk' | 'activation'>('source');
const setting = ref<DamageModeSetting>();
const activation = ref('');
const deviceCode = ref('');
const deviceLoading = ref(false);
const deviceCodeCopied = ref(false);
const deviceCodeManual = ref(false);
const loading = ref(false);
const saving = ref(false);
const error = ref('');
const t = (text: string) => props.translate?.(text) ?? text;

const titles = { source: '伤害来源', risk: '使用风险', activation: '输入激活码' };
const title = computed(() => titles[step.value]);

function resetForm() {
    step.value = 'source';
    activation.value = '';
    deviceCodeCopied.value = false;
    deviceCodeManual.value = false;
    if (setting.value) error.value = '';
}

async function load() {
    loading.value = true;
    error.value = '';
    try {
        const response = await fetch('/api/cn149_damage_mode', { cache: 'no-store' });
        if (!response.ok) throw new Error();
        setting.value = await response.json() as DamageModeSetting;
    } catch {
        error.value = '无法读取伤害来源。';
    } finally {
        loading.value = false;
    }
}

async function openActivation() {
    step.value = 'activation';
    if (deviceCode.value || deviceLoading.value) return;
    deviceLoading.value = true;
    error.value = '';
    try {
        const response = await fetch('/api/cn149_device_code', { method: 'POST', cache: 'no-store' });
        if (!response.ok) throw new Error();
        const device = await response.json() as { deviceCode: string };
        deviceCode.value = device.deviceCode;
    } catch {
        if (step.value === 'activation') error.value = '无法读取设备码，请重试。';
    } finally {
        deviceLoading.value = false;
    }
}

async function copyDeviceCode() {
    try {
        await navigator.clipboard.writeText(deviceCode.value);
        deviceCodeCopied.value = true;
    } catch {
        deviceCodeManual.value = true;
    }
}

async function saveMode(mode: DamageMode) {
    if (saving.value || (mode === 'estimate' && setting.value?.mode === 'estimate')) return;
    if (mode === 'raw' && (step.value !== 'activation' || !activation.value.trim() || !deviceCode.value)) return;
    saving.value = true;
    error.value = '';
    try {
        const request = mode === 'raw'
            ? { mode, riskAccepted: true, activation: activation.value.trim() }
            : { mode };
        const response = await fetch('/api/cn149_damage_mode', {
            method: 'PUT',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(request),
        });
        if (response.status === 422) {
            error.value = '激活码无效或不属于当前设备，请核对后再试。';
            return;
        }
        if (!response.ok) throw new Error();
        setting.value = await response.json() as DamageModeSetting;
        if (mode === 'raw') open.value = false;
    } catch {
        error.value = '无法保存伤害来源。';
    } finally {
        saving.value = false;
    }
}

watch(open, (visible) => {
    if (!visible) resetForm();
});
onMounted(load);
</script>

<style scoped>
.cn149-mode-trigger {
    white-space: nowrap;
}

.cn149-mode-current {
    color: var(--ui-color-accent);
    font-size: 11px;
    font-weight: 700;
}

.cn149-mode-dialog {
    background: var(--ui-theme-raised, rgb(var(--v-theme-surface)));
    color: var(--ui-theme-text, rgb(var(--v-theme-on-surface)));
}

.cn149-mode-options,
.cn149-activation-form {
    display: grid;
    gap: 10px;
}

.cn149-device-code {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px;
}

.cn149-device-code-manual {
    font-size: 12px;
    overflow-wrap: anywhere;
    user-select: all;
}

.cn149-mode-option {
    display: grid;
    gap: 4px;
    padding: 9px 12px;
    color: inherit;
    text-align: start;
    border: 1px solid var(--ui-theme-border);
    border-radius: 6px;
}

.cn149-mode-option[aria-pressed="true"] {
    border-color: var(--ui-color-accent);
    background: var(--ui-theme-control);
    box-shadow: inset 3px 0 var(--ui-color-accent);
}

.cn149-mode-option span {
    font-size: 12px;
    color: var(--ui-theme-muted, inherit);
}

.cn149-mode-error {
    margin-top: 8px;
    color: rgb(var(--v-theme-error));
}
</style>
