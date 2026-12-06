export interface DataCleanupSettings { promptEnabled: boolean; sizeGB: number; ageDays: number; match: 'any' | 'all' }
export interface ManagedDataFile { id: string; path: string; name: string; category: string; size: number; createdAt: string; modifiedAt: string; generatedAt?: string; protected?: string; duplicate: boolean }
export interface LegacyDataDirectory { path: string; count: number; bytes: number; oldest?: string; newest?: string; kept: boolean; error?: string }
export interface DataManagementStatus {
    directory: string; defaultDirectory: string; settings: DataCleanupSettings;
    location: { current: string; pending?: { source: string; target: string }; lastError?: string };
    logCount: number; logBytes: number; shouldPrompt: boolean; exceedsSize: boolean; exceedsAge: boolean;
    legacyPrompt: boolean; legacy: LegacyDataDirectory[];
}
export interface DataScan { token: string; directory: string; files: ManagedDataFile[]; duplicateCount?: number }
// Include inactive profiles; refresh references again before confirmation.
export function dataAudioReferences() {
    const ids = new Set<string>();
    try {
        for (let i = 0; i < localStorage.length; i++) {
            const key = localStorage.key(i);
            if (!key || !key.startsWith('dilmeter')) continue;
            for (const id of (localStorage.getItem(key) || '').match(/[a-f0-9]{64}/g) || []) ids.add(id);
        }
        for (const element of document.querySelectorAll<HTMLElement>('[data-custom-sound-id]')) {
            const id = element.dataset.customSoundId || '';
            if (/^[a-f0-9]{64}$/.test(id)) ids.add(id);
        }
        return { audioRefs: [...ids], refsComplete: true };
    } catch { return { audioRefs: [...ids], refsComplete: false }; }
}
export async function dataManagementRequest<T>(body?: object): Promise<T> {
    const response = await fetch('/api/data_management', body
        ? { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body), cache: 'no-store' }
        : { cache: 'no-store' });
    const result = await response.json();
    if (!response.ok) throw new Error(result.error || `请求失败（${response.status}）`);
    return result as T;
}
export const dataCategoryName: Record<string, string> = { logs: '日志与抓包', 'custom-audio': '未使用音效', 'audio-cache': '内置音效缓存', 'resource-pack': '资源包缓存', legacy: '旧版文件' };
export function dataBytes(value: number): string {
    if (!value) return '0 B';
    const units = ['B', 'KB', 'MB', 'GB', 'TB']; const index = Math.min(Math.floor(Math.log(value) / Math.log(1024)), units.length - 1);
    return `${(value / 1024 ** index).toFixed(index > 1 ? 1 : 0)} ${units[index]}`;
}
export function dataDate(value?: string): string { return value ? new Date(value).toLocaleString('zh-CN', { hour12: false }) : '—'; }
