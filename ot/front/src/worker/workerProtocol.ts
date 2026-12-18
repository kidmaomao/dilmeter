// Worker 訊息協議 - 無 Vue、無外部依賴

export type SnapshotBody = {
    Height: number;
    Weight: number;
    Upper: number;
    Lower: number;
};

export type SnapshotCondition = {
    AtMs?: number;
    Snapshot?: boolean;
    Id: string;
    At: number;
    CCId: number;
    DisableAt: number;
    DisableAtMs?: number;
    AttackerId: string;
    Metadata?: string;
    DurationMs?: number;
};

export type SnapshotConditionState = {
    At: number;
    List: SnapshotCondition[];
};

export type SnapshotItem = {
    PocketType: number;
    ItemId: number;
    Color1: string;
    Color2: string;
    Color3: string;
    Color5: string;
    Color6: string;
    Color7: string;
};

export type SnapshotDamage = {
    AwakeningAtMs?: number;
    Id: string;
    At: number;
    AtMs?: number;
    TargetId: string;
    SkillId: number;
    Damage: number;
    IsCritical: boolean;
    IsDelayed: boolean;
    FromHealthDelta?: boolean;
    Conditions: SnapshotCondition[];
    TargetConditions: SnapshotCondition[];
    PetId: string;
};

export type SnapshotHealthLoss = {
    Id: string;
    At: number;
    Damage: number;
};

export type SnapshotEntity = {
    id: string;
    raceId: number;
    name: string;
    guildName: string;
    ownerId: string;
    finisherId: string;
    body: SnapshotBody;
    totalTakeDamage: number;
    takeDamages: SnapshotDamage[];
    totalApplyDamage: number;
    applyDamages: SnapshotDamage[];
    conditionMap: Record<number, SnapshotCondition>;
    conditionRefreshGuardAt?: Record<number, number>;
    conditionHistory: SnapshotConditionState[];
    equipItemMap: Record<number, SnapshotItem>;
    statMap: Record<number, number>;
    vitalHistory?: import("../battleChartHistory").BattleVitalPoint[];
    appearedAt?: number;
    groupKey: string;
};

export type SnapshotGroup = {
    id: string;
    raceId: number;
    name: string;
    body: SnapshotBody;
    totalTakeDamage: number;
    takeDamages: SnapshotDamage[];
};

export type WorkerSnapshot = {
    skillEnergy?: Record<string, Record<number, import("../protocols").eventSkillEnergy>>;
    localEntityId?: string;
    localEntityReliable?: boolean;
    selectedTargetId?: string;
    activeEntityMap?: Record<string, boolean>;
    resumeState?: {
        awakening?: [string, import("../awakening").AwakeningState][];
        pendingHealthDamages: Record<string, any[]>;
        lastHealthMap: Record<string, number>;
        pendingStatMap: Record<string, Record<number, number>>;
        pendingConditionEvents?: Record<string, (import("../protocols").eventCharacterConditionEnable | import("../protocols").eventCharacterConditionDisable)[]>;
    };
    entities: Record<string, SnapshotEntity>;
    groups: Record<string, SnapshotGroup>;
    damages: any[]; // protocols.eventDamage[]
    /** Server-confirmed skill actions; absent in legacy records. */
    skillActions?: any[]; // protocols.eventSkillAction[]
    skillCooldowns?: import("../protocols").eventSkillCooldown[];
    statUpdates?: import("../protocols").eventStatUpdate[];
    musicPerformances?: import("../musicPerformance").MusicPerformance[];
    arcanaSignals?: import("../protocols").eventArcanaSignal[];
    kpiAimSamples?: import("../arcanaKpi").KpiAimSample[];
    /** Health-bar reconciled damage; absent in legacy records. */
    effectiveDamages?: any[]; // protocols.eventDamage[]
    /** Authoritative body-health decreases; absent in legacy records. */
    healthLosses?: SnapshotHealthLoss[];
    collectorDamages: SnapshotDamage[]; // dcManager._damages
};

export type WorkerInMessage = {
    type: "process";
    ndjson: string;
};

export type WorkerOutMessage =
    | { type: "progress"; pct: number; phase: "parse" | "process" }
    | { type: "done"; snapshot: WorkerSnapshot }
    | { type: "error"; message: string };
