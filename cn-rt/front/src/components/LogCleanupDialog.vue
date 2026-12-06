<template>
    <v-dialog v-model="open" max-width="1040" :persistent="busy">
        <v-card class="data-manager">
            <v-card-title>数据管理</v-card-title>
            <v-card-text>
                <p class="data-path">当前数据目录：<strong>{{ status?.directory || '读取中…' }}</strong></p>
                <p v-if="status?.shouldPrompt" role="status">已达到你设置的日志提醒条件。当前 {{ status.logCount }} 个日志，共 {{ dataBytes(status.logBytes) }}。</p>
                <v-alert v-if="error" type="error" density="compact" class="mb-3">{{ error }}</v-alert>
                <v-alert v-if="message" type="info" density="compact" class="mb-3">{{ message }}</v-alert>
                <nav aria-label="数据管理分类" class="data-tabs"><button v-for="item in tabs" :key="item.key" type="button" :disabled="busy" :aria-pressed="tab === item.key" @click="tab = item.key; confirmation = null">{{ item.name }}</button></nav>
                <section v-if="tab === 'files'" aria-label="手动清理文件">
                    <p>可手动选择文件，不必等到达到提醒条件。正在使用的日志和被设置、保存方案引用的音效会保留。</p>
                    <button :disabled="busy" @click="scanFiles">{{ busy ? '正在检查…' : '扫描可清理文件' }}</button>
                    <template v-if="scan">
                        <div class="data-row"><label v-for="(name, key) in categories" :key="key"><input v-model="selectedCategories" type="checkbox" :value="key" :disabled="busy" @change="resetSelection" />{{ name }}</label></div>
                        <div class="data-row"><label>修改日期早于 <input v-model="before" type="date" :disabled="busy" @change="resetSelection" /></label><button :disabled="busy" @click="before = ''; resetSelection()">不限日期</button><label>文件至少 <input v-model.number="minMB" type="number" min="0" step="1" :disabled="busy" @input="resetSelection" />MB</label></div>
                        <p class="data-note">内置音效缓存可自动重建。配置、浏览器数据、战斗记录库、已安装资源包和 addons 会保留。</p>
                    </template>
                </section>
                <section v-if="tab === 'settings'" aria-label="数据提示条件">
                    <p>这些条件只控制提示，不会自动删除文件；设为 0 可关闭对应条件。</p>
                    <label class="data-row"><input v-model="settings.promptEnabled" type="checkbox" :disabled="busy" />启用日志清理提示</label>
                    <div class="data-row"><label>日志总大小超过 <input v-model.number="settings.sizeGB" type="number" min="0" max="10240" step="0.1" :disabled="busy" />GB</label></div>
                    <div class="data-row"><label>含有超过 <input v-model.number="settings.ageDays" type="number" min="0" max="3650" step="1" :disabled="busy" />天的历史日志</label></div>
                    <div class="data-row"><label>条件关系 <select v-model="settings.match" :disabled="busy"><option value="any">满足任意一个条件</option><option value="all">同时满足已启用的条件</option></select></label></div>
                    <button :disabled="busy" @click="saveSettings">保存提示条件</button>
                </section>
                <section v-if="tab === 'location'" aria-label="数据保存位置">
                    <p>默认位置：<span class="data-path">{{ status?.defaultDirectory }}</span></p>
                    <p>选择一个空文件夹。完全退出并重新启动后，将整体移动日志、音效、设置和浏览器数据；校验通过后移除原文件。</p>
                    <div class="data-row"><label class="data-destination">新数据目录 <input v-model="destination" type="text" :disabled="busy" placeholder="例如 D:\Dilmeter-data" /></label><button :disabled="busy" @click="chooseFolder('current')">选择文件夹</button></div>
                    <button :disabled="busy || !destination.trim()" @click="confirmLocation">安排迁移</button>
                    <div v-if="status?.location.pending" class="data-notice"><p>待重启迁移：{{ status.location.pending.source }} → {{ status.location.pending.target }}</p><button :disabled="busy" @click="cancelLocation">取消待执行迁移</button></div>
                    <p v-if="status?.location.lastError" class="data-error">上次迁移：{{ status.location.lastError }}。当前使用目录以上方显示为准。</p>
                </section>
                <section v-if="tab === 'legacy'" aria-label="旧版数据处理">
                    <p>检测原 AppData、文档文件夹及曾用目录。先核对副本，再选择保留、删除或移动到其他磁盘。</p>
                    <button :disabled="busy" @click="addLegacy">检查其他旧目录</button>
                    <p v-if="!status?.legacy.length">未发现旧版数据目录。</p>
                    <article v-for="item in status?.legacy" :key="item.path" class="legacy-card"><strong class="data-path">{{ item.path }}</strong><p>{{ item.count }} 个文件 · {{ dataBytes(item.bytes) }} <span v-if="item.kept">· 已选择保留</span></p><p>修改日期范围：{{ dataDate(item.oldest) }} ～ {{ dataDate(item.newest) }}</p><p v-if="item.error" class="data-error">{{ item.error }}</p><div class="data-row"><button :disabled="busy || Boolean(item.error)" @click="scanLegacy(item.path)">检查副本与文件日期</button><button :disabled="busy" @click="keepLegacy(item.path)">保留，不再提示这些文件</button></div></article>
                    <template v-if="legacyScan">
                        <p class="data-path">待处理旧目录：{{ legacyScan.directory }}</p><p>已核对 {{ legacyScan.duplicateCount }} 个文件与当前目录内容相同，建议删除这些副本。其余文件可移动保存。</p>
                        <button :disabled="busy || !legacyScan.duplicateCount" @click="selectLegacyDuplicates">选中已核对副本（推荐）</button>
                        <div class="data-row"><label class="data-destination">旧文件移至 <input v-model="legacyDestination" type="text" :disabled="busy" placeholder="请选择独立的空备份文件夹" /></label><button :disabled="busy" @click="chooseFolder('legacy')">选择文件夹</button><button :disabled="busy || !legacyDestination.trim()" @click="confirmLegacyMove">移动整个旧目录</button></div>
                        <p class="data-note">移动保留相对目录和修改时间，校验内容后移除源文件；不会覆盖正在使用的配置。</p>
                    </template>
                </section>
                <section v-if="activeScan && (tab === 'files' || tab === 'legacy')" aria-label="待清理文件列表">
                    <div class="data-row"><label><input type="checkbox" :checked="allSelected" :disabled="busy || !selectable.length" @change="toggleAll" />选择全部筛选结果</label><span>{{ filteredFiles.length }} 个文件，已选 {{ chosenFiles.length }} 个（{{ dataBytes(chosenBytes) }}）</span></div>
                    <div class="data-file-table"><table><thead><tr><th>选择</th><th>文件位置</th><th>生成／创建日期</th><th>大小</th><th>状态</th></tr></thead><tbody><tr v-for="file in pageFiles" :key="file.id"><td><input v-model="selectedIDs" type="checkbox" :value="file.id" :disabled="busy || Boolean(file.protected)" :aria-label="`选择 ${file.name}`" /></td><td class="data-path">{{ file.path }}<small>修改：{{ dataDate(file.modifiedAt) }}</small></td><td>{{ dataDate(file.generatedAt || file.createdAt) }}<small>{{ file.generatedAt ? '日志文件名记录的时间' : '文件创建时间' }}</small></td><td>{{ dataBytes(file.size) }}</td><td>{{ file.protected || (file.duplicate ? '已核对副本' : dataCategoryName[file.category]) }}</td></tr></tbody></table></div>
                    <div class="data-row"><button :disabled="page === 0 || busy" @click="page--">上一页</button><span>{{ page + 1 }} / {{ pageCount }}</span><button :disabled="page + 1 >= pageCount || busy" @click="page++">下一页</button><button :disabled="busy || !chosenFiles.length" @click="confirmRecycle">将所选文件移入回收站</button></div>
                </section>
                <div v-if="confirmation" class="data-confirm" role="alert"><strong>{{ confirmation.title }}</strong><p class="data-path">{{ confirmation.detail }}</p><p v-if="confirmation.action === 'recycle'">移入回收站后可还原；手动清空回收站后才会释放磁盘空间。</p><div class="data-row"><button :disabled="busy" @click="confirmation = null">返回修改</button><button :disabled="busy" @click="executeConfirmed">{{ busy ? '正在处理，请稍候…' : '确认执行' }}</button></div></div>
            </v-card-text>
            <v-card-actions><v-spacer /><v-btn :disabled="busy" @click="open = false">关闭</v-btn></v-card-actions>
        </v-card>
    </v-dialog>
</template>
<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue';
import { dataAudioReferences, dataBytes, dataCategoryName, dataDate, dataManagementRequest, type DataCleanupSettings, type DataManagementStatus, type DataScan } from '@/dataManagement';
const props = defineProps<{ modelValue: boolean }>();
const emit = defineEmits<{ 'update:modelValue': [value: boolean] }>();
const open = computed({ get: () => props.modelValue, set: value => emit('update:modelValue', value) });
const status = ref<DataManagementStatus>();
const settings = ref<DataCleanupSettings>({ promptEnabled: true, sizeGB: 10, ageDays: 60, match: 'any' });
const busy = ref(false), error = ref(''), message = ref(''), tab = ref('files');
const tabs = [{ key: 'files', name: '手动清理' }, { key: 'settings', name: '提示条件' }, { key: 'location', name: '保存位置' }, { key: 'legacy', name: '旧版数据' }];
const categories = { logs: '日志与抓包', 'custom-audio': '未使用音效', 'audio-cache': '内置音效缓存' };
const selectedCategories = ref(['logs', 'custom-audio']), before = ref(''), minMB = ref(0);
const scan = ref<DataScan>(), legacyScan = ref<DataScan>(), selectedIDs = ref<string[]>([]), page = ref(0);
const destination = ref(''), legacyDestination = ref('');
const confirmation = ref<{ action: string; title: string; detail: string; body: Record<string, unknown> } | null>(null);
const activeScan = computed(() => tab.value === 'files' ? scan.value : tab.value === 'legacy' ? legacyScan.value : undefined);
const filteredFiles = computed(() => (activeScan.value?.files || []).filter(file => tab.value === 'legacy' || selectedCategories.value.includes(file.category) && (!before.value || new Date(file.modifiedAt).getTime() < new Date(`${before.value}T00:00:00`).getTime()) && file.size >= Math.max(0, Number(minMB.value) || 0) * 1024 * 1024));
const selectable = computed(() => filteredFiles.value.filter(file => !file.protected));
const chosenFiles = computed(() => selectable.value.filter(file => selectedIDs.value.includes(file.id)));
const chosenBytes = computed(() => chosenFiles.value.reduce((total, file) => total + file.size, 0));
const allSelected = computed(() => selectable.value.length > 0 && chosenFiles.value.length === selectable.value.length);
const pageCount = computed(() => Math.max(1, Math.ceil(filteredFiles.value.length / 50)));
const pageFiles = computed(() => filteredFiles.value.slice(page.value * 50, (page.value + 1) * 50));
function resetSelection() { selectedIDs.value = []; page.value = 0; confirmation.value = null; }
watch(tab, resetSelection);
watch([selectedIDs, destination, legacyDestination], () => { confirmation.value = null; }, { deep: true, flush: "sync" });
function toggleAll() { selectedIDs.value = allSelected.value ? [] : selectable.value.map(file => file.id); confirmation.value = null; }
async function task(fn: () => Promise<void>) { if (busy.value) return; busy.value = true; error.value = ''; try { await fn(); } catch (reason) { error.value = reason instanceof Error ? reason.message : String(reason); } finally { busy.value = false; } }
async function refresh() { status.value = await dataManagementRequest<DataManagementStatus>(); settings.value = { ...status.value.settings }; }
watch(open, value => { if (value && !busy.value) void task(refresh); });
async function scanFiles() { await task(async () => { scan.value = await dataManagementRequest<DataScan>({ action: 'scan', ...dataAudioReferences() }); resetSelection(); message.value = ''; }); }
async function saveSettings() { await task(async () => { const result = await dataManagementRequest<{ message: string }>({ action: 'settings', settings: settings.value }); message.value = result.message; await refresh(); }); }
async function chooseFolder(kind: string) { await task(async () => { const { path } = await dataManagementRequest<{ path: string }>({ action: 'choose-folder' }); if (path) { if (kind === 'current') destination.value = path; else legacyDestination.value = path; } }); }
async function addLegacy() { await task(async () => { const { path } = await dataManagementRequest<{ path: string }>({ action: 'choose-folder' }); if (path) { await dataManagementRequest({ action: 'legacy-add', root: path }); await refresh(); } }); }
async function scanLegacy(root: string) { await task(async () => { legacyScan.value = await dataManagementRequest<DataScan>({ action: 'legacy-scan', root }); resetSelection(); message.value = ''; }); }
async function keepLegacy(root: string) { await task(async () => { const result = await dataManagementRequest<{ message: string }>({ action: 'legacy-keep', root }); message.value = result.message; await refresh(); }); }
function selectLegacyDuplicates() { selectedIDs.value = legacyScan.value?.files.filter(file => file.duplicate && !file.protected).map(file => file.id) || []; confirmation.value = null; }
function confirmRecycle() { if (!activeScan.value) return; confirmation.value = { action: 'recycle', title: `将 ${chosenFiles.value.length} 个文件（${dataBytes(chosenBytes.value)}）移入回收站？`, detail: activeScan.value.directory, body: { action: 'recycle', token: activeScan.value.token, ids: chosenFiles.value.map(file => file.id) } }; }
function confirmLocation() { confirmation.value = { action: 'location', title: '确认下次启动时移动全部数据？', detail: `${status.value?.directory} → ${destination.value}`, body: { action: 'location', target: destination.value } }; }
function confirmLegacyMove() { if (!legacyScan.value) return; confirmation.value = { action: 'legacy-move', title: '确认移动整个旧目录，并在校验后移除原文件？', detail: `${legacyScan.value.directory} → ${legacyDestination.value}`, body: { action: 'legacy-move', token: legacyScan.value.token, target: legacyDestination.value } }; }
async function cancelLocation() { await task(async () => { const result = await dataManagementRequest<{ message: string }>({ action: 'cancel-location' }); message.value = result.message; await refresh(); }); }
async function executeConfirmed() {
    if (!confirmation.value) return;
    const confirmed = confirmation.value;
    await task(async () => {
        const result = await dataManagementRequest<{ message: string }>({ ...confirmed.body, ...dataAudioReferences() });
        confirmation.value = null; message.value = result.message;
        if (confirmed.action === 'recycle' || confirmed.action === 'legacy-move') { scan.value = undefined; legacyScan.value = undefined; resetSelection(); }
        await refresh();
    });
}
onMounted(() => { void refresh().then(() => { if (status.value?.shouldPrompt || status.value?.legacyPrompt || status.value?.location.lastError) { tab.value = status.value.legacyPrompt ? 'legacy' : status.value.location.lastError ? 'location' : 'files'; open.value = true; } }).catch(() => {}); });
</script>
<style scoped>
.data-manager { max-height: 90vh; } .data-manager :deep(.v-card-text) { overflow-y: auto; }
p { margin: 10px 0; line-height: 1.6; } .data-tabs, .data-row { display: flex; align-items: center; flex-wrap: wrap; gap: 10px; margin: 12px 0; }
.data-tabs { border-bottom: 1px solid color-mix(in srgb, currentColor 22%, transparent); padding-bottom: 12px; } .data-tabs [aria-pressed=true] { background: rgba(var(--v-theme-primary), .18); border-color: rgb(var(--v-theme-primary)); }
button, input, select { font: inherit; color: inherit; } button, input:not([type=checkbox]), select { border: 1px solid color-mix(in srgb, currentColor 38%, transparent); border-radius: 5px; padding: 6px 9px; }
button { cursor: pointer; } button:disabled { opacity: .5; cursor: default; } input[type=number] { width: 100px; } label { display: inline-flex; align-items: center; gap: 7px; }
.data-destination { flex: 1; min-width: 290px; } .data-destination input { flex: 1; min-width: 180px; } .data-path { overflow-wrap: anywhere; word-break: break-word; }
.data-note, small { font-size: 12px; opacity: .75; } small { display: block; margin-top: 4px; } .data-error { color: rgb(var(--v-theme-error)); }
.data-confirm, .legacy-card, .data-notice { border: 1px solid color-mix(in srgb, currentColor 22%, transparent); border-radius: 7px; padding: 12px; margin: 14px 0; } .data-confirm { border-color: rgb(var(--v-theme-warning)); }
.data-file-table { max-height: 340px; overflow: auto; border: 1px solid color-mix(in srgb, currentColor 22%, transparent); } table { width: 100%; border-collapse: collapse; font-size: 12px; }
th, td { padding: 8px; text-align: left; vertical-align: top; border-bottom: 1px solid color-mix(in srgb, currentColor 18%, transparent); } th { position: sticky; top: 0; background: var(--ui-theme-surface, #f4f6fa); } td:nth-child(2) { min-width: 230px; max-width: 410px; }
</style>
