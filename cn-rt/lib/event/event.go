package event

type EventId int16

const (
	EventIdEntityAppear EventId = 1 + iota
	EventIdEntityDisappear
	EventIdDamage
	EventIdCharacterConditionEnable
	EventIdCharacterConditionDisable
	EventIdFinish
	EventIdEntityEquipItem
	EventIdEntityUnequipItem
	EventIdEntityUpdateBody
	EventIdSkillAction      EventId = 10
	EventIdLocalEntity      EventId = 11
	EventIdStatUpdate       EventId = 17
	EventIdSkillState       EventId = 18
	EventIdCombatTarget     EventId = 19
	EventIdSkillCooldown    EventId = 20
	EventIdSkillEnergy      EventId = 21
	EventIdArcanaSignal     EventId = 22
	EventIdMusicPerformance EventId = 23
	EventIdWorldProp        EventId = 24
	EventIdBrontasRay       EventId = 25
	EventIdLocalRegion      EventId = 27
	EventIdPartyRoster      EventId = 26
	EventIdBossSkillCast    EventId = 28
	EventIdFestivalFood     EventId = 29
)

const (
	EventIdMessageBox EventId = -1 - iota
)

type IEvent interface {
	GetEventId() EventId
}

type EventBase struct {
	EventId  EventId
	At       int64
	Id       string
	Sequence uint64         `json:"Sequence,omitempty"`
	ObsClock *ObsClockStamp `json:"ObsClock,omitempty"`
}

// Live observation time only. Capture At/AtMs remain unchanged for statistics.
// Session changes on process restart; offline imports never receive this stamp.
type ObsClockStamp struct {
	Session string
	AtMs    int64
}

func (t *EventBase) GetEventBase() *EventBase { return t }

func (t *EventBase) GetEventId() EventId {
	return t.EventId
}

type EventEntityAppear struct {
	EventBase
	Name      string
	RaceId    uint32
	RegionID  uint32 `json:",omitempty"`
	Height    float32
	Weight    float32
	Upper     float32
	Lower     float32
	GuildName string
	OwnerId   string
}

// EventBossSkillCast is public Boss execution evidence for configurable reminders.
// It is separate from derived mechanic signals and player cast statistics.
type EventBossSkillCast struct {
	EventBase
	SkillId uint16
	AtMs    int64
}

// EventFestivalFood contains only the normalized local meal signal.
type EventFestivalFood struct {
	EventBase
	SelfPlaced      bool `json:",omitempty"`
	SecondBiteHint  bool `json:",omitempty"`
	BaseSeconds     int  `json:",omitempty"`
	AtMs            int64
	Kind            string
	StartedMs       int64 `json:",omitempty"`
	DurationSeconds int   `json:",omitempty"`
	Estimated       bool  `json:",omitempty"`
}

type EventEntityDisappear struct {
	EventBase
}

// Verified effect-879 wire observations. Live is false for imported captures.
// There is no per-ray end time in the observed protocol.
type EventBrontasRay struct {
	DestX    uint32 `json:",omitempty"`
	DestY    uint32 `json:",omitempty"`
	MoveMode uint64 `json:",omitempty"`
	EventBase
	AtMs      int64
	Kind      string
	Direction uint16
	Lane      uint32
	DelayMs   uint32
	LeadMs    uint32
	Live      bool
	RegionID  uint32 `json:",omitempty"`
	X         uint32 `json:",omitempty"`
	Y         uint32 `json:",omitempty"`
	Moving    bool   `json:",omitempty"`
}

// EventLocalRegion reports the local player's confirmed map transfer and
// whether the destination has a recognized dungeon signal.
type EventLocalRegion struct {
	EventBase
	RegionID uint32
	Dungeon  bool
}

type PartyMember struct {
	HealthPercent int   `json:",omitempty"`
	HealthAtMs    int64 `json:",omitempty"`
	ID            string
	Name          string
	Slot          int
}

// EventPartyRoster carries the game client's actual ordered party slots.
type EventPartyRoster struct {
	EventBase
	PartyID string
	Members []PartyMember
}

type EventDamage struct {
	EventBase
	// AtMs keeps packet precision for mechanics whose repeated hit packets must
	// be grouped. At remains for backwards-compatible NDJSON imports.
	AtMs       int64
	TargetId   string
	SkillId    uint16
	Damage     float32
	IsCritical bool
	IsDelayed  bool
	// FromHealthDelta identifies damage inferred from target HP changes.
	FromHealthDelta bool `json:",omitempty"`
}

type EventCharacterConditionEnable struct {
	EventBase
	AtMs        int64 `json:",omitempty"`
	Snapshot    bool  `json:",omitempty"`
	CCId        uint32
	DisableAt   int64
	DisableAtMs int64
	AttackerId  string
	Metadata    string
	DurationMs  int64
}

type EventCharacterConditionDisable struct {
	EventBase
	AtMs int64 `json:",omitempty"`
	CCId uint32
}

// A cue is about the performer. An application or expiry is about the
// recipient. Keep both distinct from CC-based music buffs.
type EventMusicPerformance struct {
	EventCharacterConditionEnable
	Score             *ScoreEffect `json:"Score,omitempty"`
	ScoreCue          string       `json:"ScoreCue,omitempty"`
	ScoreRefreshForMs int64        `json:"ScoreRefreshForMs,omitempty"`
	ScoreEndForMs     int64        `json:"ScoreEndForMs,omitempty"`
	ScoreRecipients   []string     `json:"ScoreRecipients,omitempty"`
	// One performance can affect a different set of players on every pulse.
	// A roster without Score carries no personal bonus or attack percentage.
	ScoreCastAtMs int64 `json:"ScoreCastAtMs,omitempty"`
}

type ScoreEffect struct {
	// The native reminder uses the name in memory only. Logs and replay
	// snapshots deliberately omit the name from the notice.
	Performer        string `json:"-"`
	Name             string
	MaxAttackPercent float64
	MinAttackPercent float64 `json:"MinAttackPercent,omitempty"`
}

type EventFinish struct {
	EventBase
	AttackerId string
}

type EventEntityEquipItem struct {
	EventBase
	PocketType uint32
	ItemId     uint32
	Color1     string
	Color2     string
	Color3     string
	Color5     string
	Color6     string
	Color7     string
}

type EventEntityUnequipItem struct {
	EventBase
	PocketType uint32
}

type EventEntityUpdateBody struct {
	EventBase
	Height float32
	Weight float32
	Upper  float32
	Lower  float32
}

// EventSkillAction is emitted once for a successful local-player action in a
// CombatActionPack. AtMs retains packet millisecond precision for cooldown
// timers; EventBase.At remains populated for compatibility with existing log
// readers.
type EventSkillAction struct {
	// Confirmed Remorse ray variant from the deployment packet; 0 means unknown.
	BossLaserHits uint8 `json:"BossLaserHits,omitempty"`
	EventBase
	// Optional public-action evidence for the nine OBS ultimate skills only.
	// These fields do not upgrade fallback records into confirmed casts.
	ObservedActionType uint8  `json:",omitempty"`
	ObservedTargetId   string `json:",omitempty"`
	SkillId            uint16
	SubSkillId         uint16
	CombatActionId     uint32
	AtMs               int64
	// Preserve the caster's condition 975 at release, before later snapshots
	// or live-battle checkpoints can change the observed state.
	LanceMounted *bool `json:"LanceMounted,omitempty"`
	// MechanicSignal identifies a derived monster-mechanic event without
	// borrowing a real in-game SkillId. It is omitted for normal skill actions.
	MechanicSignal     string `json:"MechanicSignal,omitempty"`
	MechanicDurationMs int64  `json:"MechanicDurationMs,omitempty"`
	// Player selected by the Boss at mechanic deployment, if identified.
	MechanicTargetId string `json:"MechanicTargetId,omitempty"`
	// SourceId is the entity that produced the action. It differs from Id when
	// an owned marionette or deployable produced the tracked skill for the local
	// player.
	SourceId string
	// IsFallback marks actions inferred from an owned entity or a damage-phase
	// packet. Consumers must not restart a running cooldown from fallback hits.
	IsFallback bool
	// IsLocal distinguishes local player/owned actions from other actors. Remote
	// players retain their actual SourceId and must be checked by race. Older
	// logs omit this field and are treated as local by the frontend.
	IsLocal bool
}

// EventLocalEntity identifies the character controlled by this client.
// Reliable is false while a private-stat packet has only provided an unknown
// entity id; it becomes true after EntityAppear confirms either the player or
// an owned creature's player owner.
type EventLocalEntity struct {
	EventBase
	Reliable    bool
	ServerScope string `json:"ServerScope,omitempty"`
	// Reset marks a new game-server connection/channel. Consumers should clear
	// only transient identity and active-condition state while keeping damage
	// history intact.
	Reset bool
}

type EventStatUpdateEntry struct {
	StatId uint32
	Value  float64
}

// EventStatUpdate exposes public entity attributes needed for boss HP and
// progress monitoring. Private marks attributes addressed to this client.
type EventStatUpdate struct {
	EventBase
	ManaMaximum float64 `json:",omitempty"`
	AtMs        int64   `json:",omitempty"`
	Private     bool
	Stats       []EventStatUpdateEntry
}

// EventSkillState reports local skill lifecycles that are not successful
// actions/cooldowns. Scope "aim" marks target acquisition for an aimed skill;
// scope "active" marks a sustained skill such as Final Shot being enabled.
type EventSkillState struct {
	EventBase
	AtMs     int64
	SkillId  uint16
	Scope    string
	Active   bool
	TargetId string `json:"TargetId,omitempty"`
}

// EventCombatTarget follows the target explicitly selected by the local
// player. TargetId is empty when the selection is cleared.
type EventCombatTarget struct {
	EventBase
	AtMs     int64
	TargetId string `json:"TargetId,omitempty"`
}

// EventSkillCooldown reports an authoritative server change to one skill's
// current cooldown. Reset is used by opcode 27049; ReduceMs is populated by
// opcode 27069/27070 or a configured SLST astrology critical-hit signal.
type EventSkillCooldown struct {
	EventBase
	AtMs     int64
	SkillId  uint16
	Reset    bool
	ReduceMs uint32
	Signal   string `json:"Signal,omitempty"`
}

type EventMessageBox struct {
	EventBase
	Message string
}

// EventSkillEnergy carries an authoritative per-skill server gauge.
type EventSkillEnergy struct {
	EventBase
	SkillId uint16
	Percent float64
	Active  bool
}

// EventArcanaSignal retains packet counters and zone creation parameters for
// KPI replay. Zone creation alone does not establish target coverage.
type EventArcanaSignal struct {
	EventBase
	AtMs           int64
	SkillId        uint16
	Signal         string
	CastAtMs       int64  `json:"CastAtMs,omitempty"`
	FirstHitAtMs   int64  `json:"FirstHitAtMs,omitempty"`
	ReverseAtMs    int64  `json:"ReverseAtMs,omitempty"`
	ReverseEndAtMs int64  `json:"ReverseEndAtMs,omitempty"`
	ReadyAtMs      int64  `json:"ReadyAtMs,omitempty"`
	TargetId       string `json:"TargetId,omitempty"`
	Count          uint32
	Phase          uint32 `json:"Phase,omitempty"`
	Complete       bool
	Kind           uint32   `json:"Kind,omitempty"`
	DurationMs     uint32   `json:"DurationMs,omitempty"`
	Range          float32  `json:"Range,omitempty"`
	X              float32  `json:"X,omitempty"`
	Y              float32  `json:"Y,omitempty"`
	Value          float32  `json:"Value,omitempty"`
	UpperValue     float32  `json:"UpperValue,omitempty"`
	Maximum        float32  `json:"Maximum,omitempty"`
	Rate           float32  `json:"Rate,omitempty"`
	ObjectIds      []string `json:"ObjectIds,omitempty"`
}

// EventWorldProp retains verified mechanism-object coordinates and removals.
type EventWorldProp struct {
	EventBase
	AtMs     int64
	PropID   uint32
	RegionID uint32
	X        float64
	Y        float64
	State    string
	Active   bool
}
