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
                            :disabled="saving || loading"
                            @click="saveMode('estimate')"
                        >
                            <strong>{{ t('扣血估算') }}</strong>
                            <span>{{ t('锁血、溢伤、合并命中或缺少血量更新时，估算可能少计或漏计。') }}</span>
                        </button>
                        <button
                            type="button"
                            class="cn149-mode-option"
                            :aria-pressed="setting.mode === 'raw'"
                            :disabled="saving || loading"
                            @click="selectRaw(false)"
                        >
                            <strong>
                                {{ t('原始伤害') }}
                                <small v-if="setting.privateConfigReady" class="cn149-mode-current">{{ t('已激活') }}</small>
                            </strong>
                            <span>{{ t(setting.privateConfigReady ? '已保存到当前 Windows 账户，切换模式无需再次输入激活码。' : '直接读取服务器记录的伤害。') }}</span>
                        </button>
                        <v-btn v-if="setting.privateConfigReady" :disabled="saving || loading" size="small" variant="text" @click="selectRaw(true)">
                            {{ t('更新激活码') }}
                        </v-btn>
                    </div>
                    <v-progress-linear v-else-if="loading" indeterminate :aria-label="t('正在读取伤害来源')" />
                    <v-btn v-if="error && !setting" variant="text" @click="load">{{ t('重试') }}</v-btn>
                </template>
                <p v-else-if="step === 'risk'">
                    {{ t('原始伤害功能会解码游戏数据。请先确认游戏运营方的使用规则，继续即表示你已了解并愿意自行承担使用风险。') }}
                    <strong v-if="canReuse" class="cn149-saved-hint">{{ t('确认后将使用本机已保存的激活配置。') }}</strong>
                </p>
                <form v-else id="cn149-activation-form" class="cn149-activation-form" @submit.prevent="saveMode('raw')">
                    <div class="activation-step">
                        <strong>{{ t('1. 选择一种联系方式') }}</strong>
                        <div class="activation-contacts">
                            <div class="activation-qq">
                                <a :href="qqLink" rel="noopener noreferrer" @click="openContact($event, true)">
                                    {{ t('QQ 添加好友') }} <v-icon icon="mdi-open-in-new" size="13" />
                                </a>
                                <span class="activation-number">{{ qqNumber }}</span>
                                <button type="button" :title="t('复制 QQ 号')" :aria-label="t('复制 QQ 号')" @click="copyQQ">
                                    <v-icon :icon="qqCopied ? 'mdi-check' : 'mdi-content-copy'" size="14" />
                                </button>
                            </div>
                            <a class="activation-discord" :href="discordLink" target="_blank" rel="noopener noreferrer" @click="openContact($event, false)">
                                <span>{{ t('Discord 授权') }} <v-icon icon="mdi-open-in-new" size="13" /></span>
                                <span>mao#2776</span>
                            </a>
                        </div>
                        <small role="status">{{ t(contactHint || '若 QQ 未打开，请搜索上方号码添加好友。') }}</small>
                    </div>
                    <div class="activation-step">
                        <strong>{{ t('2. 复制设备码，粘贴到对应对话并发送') }}</strong>
                        <div class="cn149-device-code">
                            <v-btn v-if="deviceCode" type="button" size="small" color="primary" variant="tonal" @click="copyDeviceCode">
                                <v-icon :icon="deviceCodeCopied ? 'mdi-check' : 'mdi-content-copy'" size="14" class="mr-1" />
                                {{ t(deviceCodeCopied ? '已复制指令' : '复制设备码') }}
                            </v-btn>
                            <v-btn v-else type="button" size="small" variant="outlined" :loading="deviceLoading" @click="openActivation">
                                {{ t('读取设备码') }}
                            </v-btn>
                            <small role="status">
                                <template v-if="deviceCodeCopied">{{ t('已复制，可直接粘贴发送。') }}</template>
                                <template v-else-if="!deviceCodeManual">{{ t('自动带上') }} <code>/解码</code> {{ t('指令') }}</template>
                            </small>
                        </div>
                        <template v-if="deviceCodeManual">
                            <small role="status">{{ t('无法自动复制，请手动复制下方整行指令。') }}</small>
                            <code class="cn149-device-code-manual" tabindex="0">{{ deviceCommand }}</code>
                        </template>
                    </div>
                    <strong>{{ t('3. 粘贴收到的激活码') }}</strong>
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
                <v-btn v-else-if="step === 'risk'" color="primary" :loading="saving" @click="confirmRisk">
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
import { openExternalLink } from '@/lib/openExternalLink';

type DamageMode = 'estimate' | 'raw';
type DamageModeSetting = { mode: DamageMode; privateConfigReady: boolean };
const props = defineProps<{ translate?: (text: string) => string }>();

const open = ref(false);
const step = ref<'source' | 'risk' | 'activation'>('source');
const setting = ref<DamageModeSetting>();
const activation = ref('');
const replacing = ref(false);
const canReuse = computed(() => setting.value?.privateConfigReady === true && !replacing.value);
const qqNumber = '2756229989';
const qqLink = 'tencent://AddContact/?fromId=45&fromSubId=1&subcmd=all&uin=' + qqNumber + '&website=';
const discordLink = 'https://discord.com/oauth2/authorize?client_id=1582694170059874306&integration_type=1&scope=applications.commands';
const contactHint = ref('');
const qqCopied = ref(false);
const deviceCode = ref('');
// This command must be identical across UI languages. Neither link receives the code.
const deviceCommand = computed(() => deviceCode.value ? '/解码 ' + deviceCode.value : '');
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
    replacing.value = false;
    contactHint.value = '';
    qqCopied.value = false;
    deviceCodeCopied.value = false;
    deviceCodeManual.value = false;
    if (setting.value) error.value = '';
}

async function load() {
    if (loading.value || saving.value) return;
    loading.value = true;
    error.value = '';
    try {
        const response = await fetch('/api/cn149_damage_mode', { cache: 'no-store' });
        if (!response.ok) throw new Error();
        setting.value = await response.json() as DamageModeSetting;
    } catch {
        setting.value = undefined;
        error.value = '无法读取伤害来源。';
    } finally {
        loading.value = false;
    }
}

function selectRaw(replace: boolean) {
    if (!replace && setting.value?.mode === 'raw' && setting.value.privateConfigReady) {
        open.value = false;
        return;
    }
    replacing.value = replace;
    step.value = 'risk';
    error.value = '';
}

async function confirmRisk() {
    if (step.value !== 'risk' || saving.value) return;
    if (canReuse.value) await saveMode('raw');
    else await openActivation();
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
        const code = device.deviceCode.trim();
        if (!code || /[\r\n]/.test(code)) throw new Error();
        deviceCode.value = code;
    } catch {
        if (step.value === 'activation') error.value = '无法读取设备码，请重试。';
    } finally {
        deviceLoading.value = false;
    }
}

function openContact(event: MouseEvent, qq: boolean) {
    contactHint.value = '';
    void openExternalLink(event, message => {
        contactHint.value = qq && message ? '无法打开 QQ，请搜索上方号码添加好友。' : message;
    });
}

async function copyQQ() {
    qqCopied.value = false;
    deviceCodeCopied.value = false;
    try {
        await navigator.clipboard.writeText(qqNumber);
        qqCopied.value = true;
        contactHint.value = '已复制 QQ 号。添加好友后，请再复制设备码。';
    } catch {
        contactHint.value = '请选中上方 QQ 号手动复制。';
    }
}

async function copyDeviceCode() {
    if (!deviceCommand.value) return;
    deviceCodeCopied.value = false;
    deviceCodeManual.value = false;
    contactHint.value = '';
    qqCopied.value = false;
    try {
        await navigator.clipboard.writeText(deviceCommand.value);
        deviceCodeCopied.value = true;
    } catch {
        deviceCodeManual.value = true;
    }
}

async function saveMode(mode: DamageMode) {
    if (saving.value || (mode === 'estimate' && setting.value?.mode === 'estimate')) return;
    const reuseSaved = mode === 'raw' && step.value === 'risk' && canReuse.value;
    if (mode === 'raw' && !reuseSaved && (step.value !== 'activation' || !activation.value.trim() || !deviceCode.value)) return;
    saving.value = true;
    error.value = '';
    try {
        const request = mode === 'estimate' ? { mode }
            : reuseSaved ? { mode, riskAccepted: true, reuseSaved: true }
            : { mode, riskAccepted: true, activation: activation.value.trim() };
        const response = await fetch('/api/cn149_damage_mode', {
            method: 'PUT',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(request),
        });
        if (reuseSaved && response.status === 409) {
            // The protected file may have moved since the dialog was opened.
            if (setting.value) setting.value.privateConfigReady = false;
            await openActivation();
            if (!error.value) error.value = '已保存的配置无法读取，请重新输入激活码。';
            return;
        }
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
    if (visible) void load();
    else resetForm();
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

.cn149-saved-hint {
    display: block;
    margin-top: 10px;
    color: var(--ui-color-accent);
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

.activation-step { display: grid; gap: 6px; }
.cn149-activation-form strong { font-size: 13px; }
.activation-step small { color: var(--ui-theme-muted, inherit); line-height: 1.5; }
.activation-contacts { display: grid; grid-template-columns: repeat(auto-fit, minmax(152px, 1fr)); gap: 8px; }
.activation-contacts a { color: var(--ui-color-accent); text-decoration: none; font-weight: 600; }
.activation-contacts a:hover { text-decoration: underline; }
.activation-qq, .activation-discord {
    display: grid;
    gap: 3px;
    align-items: center;
    padding: 8px 10px;
    font-size: 13px;
    border: 1px solid var(--ui-theme-border);
    border-radius: 6px;
    background: var(--ui-theme-control);
}
.activation-qq { grid-template-columns: max-content 24px; }
.activation-qq a { grid-column: 1 / -1; }
.activation-qq button { height: 22px; color: var(--ui-color-accent); }
.activation-discord span:last-child, .activation-number { color: var(--ui-theme-text); font-weight: 500; }
.activation-number { user-select: all; font-variant-numeric: tabular-nums; }

.cn149-device-code {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px;
}

.cn149-device-code-manual {
    font-size: 12px;
    padding: 6px 8px;
    background: var(--ui-theme-control);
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
