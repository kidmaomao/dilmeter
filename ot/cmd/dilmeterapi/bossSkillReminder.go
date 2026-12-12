package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"sort"
	"strconv"
	"time"

	"gitlab.com/prilus/mabidilmeter/lib/event"
	"gitlab.com/prilus/mabidilmeter/lib/packet"
)

//go:embed bossSkillCatalog.json
var bossSkillCatalogJSON []byte

type bossSkillDefinition struct {
	ID               uint16 `json:"id"`
	Name             string `json:"name"`
	ExistingMechanic string `json:"existingMechanic,omitempty"`
}
type bossSkillGroup struct {
	Key     string                `json:"key"`
	Name    string                `json:"name"`
	Dungeon string                `json:"dungeon"`
	RaceIDs []uint32              `json:"raceIds"`
	Skills  []bossSkillDefinition `json:"skills"`
}

var bossSkillCatalog = func() []bossSkillGroup {
	var result []bossSkillGroup
	if err := json.Unmarshal(bossSkillCatalogJSON, &result); err != nil {
		panic(err)
	}
	return result
}()

func bossSkillKey(group bossSkillGroup, skill bossSkillDefinition) string {
	return fmt.Sprintf("boss-skill:%s:%d", group.Key, skill.ID)
}
func findBossSkill(key string) (bossSkillGroup, bossSkillDefinition, bool) {
	for _, group := range bossSkillCatalog {
		for _, skill := range group.Skills {
			if bossSkillKey(group, skill) == key && skill.ExistingMechanic == "" {
				return group, skill, true
			}
		}
	}
	return bossSkillGroup{}, bossSkillDefinition{}, false
}
func findBossSkillForRace(race uint32, id uint16) (string, bool) {
	for _, group := range bossSkillCatalog {
		if !nativeUint32Contains(group.RaceIDs, race) {
			continue
		}
		for _, skill := range group.Skills {
			if skill.ID == id && skill.ExistingMechanic == "" {
				return bossSkillKey(group, skill), true
			}
		}
	}
	return "", false
}

type nativeBossSkillSound struct {
	Kind    string `json:"kind"`
	SoundID string `json:"soundId"`
	Name    string `json:"name"`
}
type nativeBossSkillRule struct {
	Enabled bool                 `json:"enabled"`
	Show    bool                 `json:"show"`
	X       int                  `json:"x"`
	Y       int                  `json:"y"`
	Sound   nativeBossSkillSound `json:"sound"`
	Delays  []float64            `json:"delays"`
}

func normalizeBossSkillRule(rule nativeBossSkillRule) nativeBossSkillRule {
	rule.X = clampNativeReminderInt(rule.X, -32000, 32000, 850)
	rule.Y = clampNativeReminderInt(rule.Y, -32000, 32000, 280)
	switch rule.Sound.Kind {
	case "none", "electronic", "skill-ready", "custom":
	default:
		rule.Sound.Kind = "none"
	}
	if len(rule.Sound.SoundID) > 128 {
		rule.Sound.SoundID = ""
	}
	if len(rule.Sound.Name) > 540 {
		rule.Sound.Name = ""
	}
	values := make([]float64, 0, 8)
	for i, delay := range rule.Delays {
		if i >= 8 {
			break
		}
		if !math.IsNaN(delay) && !math.IsInf(delay, 0) && delay >= 0 && delay <= 300 {
			values = append(values, math.Round(delay*10)/10)
		}
	}
	sort.Float64s(values)
	rule.Delays = make([]float64, 0, 8)
	for _, delay := range values {
		if len(rule.Delays) == 0 || delay != rule.Delays[len(rule.Delays)-1] {
			rule.Delays = append(rule.Delays, delay)
		}
	}
	if len(rule.Delays) == 0 {
		rule.Delays = []float64{0}
	}
	return rule
}
func normalizeBossSkillRules(rules map[string]nativeBossSkillRule) map[string]nativeBossSkillRule {
	result := make(map[string]nativeBossSkillRule)
	for key, rule := range rules {
		if _, _, valid := findBossSkill(key); valid {
			result[key] = normalizeBossSkillRule(rule)
		}
	}
	return result
}

type bossSkillSchedule struct {
	Key, Source   string
	StartedAtMs   int64
	Next          int
	Rule          nativeBossSkillRule
	Preview       bool
	Volume, Scale int
}
type bossSkillVisible struct {
	Item    nativeBossMechanicOverlayItem
	Source  string
	Preview bool
}
type bossSkillRuntime struct {
	Pending       []bossSkillSchedule
	Visible       map[string]bossSkillVisible
	Seen          map[string]int64
	Generation    uint64
	CaptureActive bool
}

func (runtime *nativeReminderRuntime) observeBossSkillEvent(current event.IEvent) {
	switch value := current.(type) {
	case *event.EventLocalRegion:
		runtime.bossSkills = bossSkillRuntime{}
	case *event.EventEntityDisappear:
		runtime.cancelBossSkills(value.Id)
	case *event.EventFinish:
		runtime.cancelBossSkills(value.Id)
	case *event.EventBossSkillCast:
		source := runtime.entities[value.Id]
		if source == nil || !source.Known || !source.Active || source.Defeated {
			return
		}
		key, valid := findBossSkillForRace(source.RaceID, value.SkillId)
		rule, configured := runtime.settings.BossMechanics.SkillRules[key]
		if !valid || !configured || !rule.Enabled {
			return
		}
		atMs := nativeEventAtMs(value.At, value.AtMs)
		if source.AppearedAt > 0 && atMs < source.AppearedAt*1000 {
			return
		}
		seenKey := value.Id + ":" + key
		if previous, exists := runtime.bossSkills.Seen[seenKey]; exists && atMs-previous < 500 {
			return
		}
		if runtime.bossSkills.Seen == nil {
			runtime.bossSkills.Seen = make(map[string]int64)
		}
		// Bounded independently of configuration and of how long capture runs.
		if len(runtime.bossSkills.Seen) >= 256 {
			for k, at := range runtime.bossSkills.Seen {
				if atMs-at > 300000 {
					delete(runtime.bossSkills.Seen, k)
				}
			}
			if len(runtime.bossSkills.Seen) >= 256 {
				return
			}
		}
		runtime.bossSkills.Seen[seenKey] = atMs
		runtime.enqueueBossSkill(bossSkillSchedule{Key: key, Source: value.Id, StartedAtMs: atMs, Rule: rule})
	}
}
func (runtime *nativeReminderRuntime) enqueueBossSkill(schedule bossSkillSchedule) {
	if len(runtime.bossSkills.Pending) >= 128 {
		return
	}
	runtime.bossSkills.Pending = append(runtime.bossSkills.Pending, schedule)
}
func (runtime *nativeReminderRuntime) cancelBossSkills(source string) {
	if source == runtime.localID {
		runtime.bossSkills = bossSkillRuntime{}
		return
	}
	kept := runtime.bossSkills.Pending[:0]
	for _, pending := range runtime.bossSkills.Pending {
		if pending.Source != source {
			kept = append(kept, pending)
		}
	}
	runtime.bossSkills.Pending = kept
	for key, visible := range runtime.bossSkills.Visible {
		if visible.Source == source {
			delete(runtime.bossSkills.Visible, key)
		}
	}
	// Entity ids may be reused after leaving visibility.
	for key := range runtime.bossSkills.Seen {
		if len(key) > len(source) && key[:len(source)+1] == source+":" {
			delete(runtime.bossSkills.Seen, key)
		}
	}
}
func (runtime *nativeReminderRuntime) bossSkillSourceActive(source string) bool {
	entity := runtime.entities[source]
	return entity != nil && entity.Active && !entity.Defeated
}
func (runtime *nativeReminderRuntime) evaluateBossSkillReminders(now time.Time) {
	nowMs := now.UnixMilli()
	capturing := getAppStatus().Capturing
	if runtime.bossSkills.CaptureActive && !capturing {
		kept := runtime.bossSkills.Pending[:0]
		for _, pending := range runtime.bossSkills.Pending {
			if pending.Preview {
				kept = append(kept, pending)
			}
		}
		runtime.bossSkills.Pending = kept
		for key, visible := range runtime.bossSkills.Visible {
			if !visible.Preview {
				delete(runtime.bossSkills.Visible, key)
			}
		}
		runtime.bossSkills.Seen = nil
	}
	runtime.bossSkills.CaptureActive = capturing
	kept := runtime.bossSkills.Pending[:0]
	for _, pending := range runtime.bossSkills.Pending {
		if !pending.Preview && !runtime.bossSkillSourceActive(pending.Source) {
			continue
		}
		// Keep every due stage, including nearby stages processed in the same
		// tick. Expired warnings after suspension are skipped, never replayed.
		for pending.Next < len(pending.Rule.Delays) && nowMs >= pending.StartedAtMs+int64(pending.Rule.Delays[pending.Next]*1000) {
			due := pending.Next
			pending.Next++
			if nowMs-(pending.StartedAtMs+int64(pending.Rule.Delays[due]*1000)) > 1500 {
				continue
			}
			group, skill, valid := findBossSkill(pending.Key)
			if valid {
				rule := pending.Rule
				volume, scale := runtime.settings.BossMechanics.Volume, runtime.settings.BossMechanics.ScalePercent
				if pending.Preview {
					volume, scale = pending.Volume, pending.Scale
				} else {
					rule.X, rule.Y = runtime.settings.BossMechanics.SkillRules[pending.Key].X, runtime.settings.BossMechanics.SkillRules[pending.Key].Y
				}
				if rule.Sound.Kind != "none" && runtime.playSound != nil {
					runtime.playSound(nativeReminderSoundRequest{Kind: rule.Sound.Kind, SoundID: rule.Sound.SoundID, Volume: volume, EnqueuedAtMs: nowMs, Priority: true})
				}
				if rule.Show {
					if runtime.bossSkills.Visible == nil {
						runtime.bossSkills.Visible = make(map[string]bossSkillVisible)
					}
					runtime.bossSkills.Generation++
					item := nativeBossMechanicOverlayItem{Key: pending.Key, Name: skill.Name, SkillName: group.Name, ReminderText: fmt.Sprintf("第 %d 次 · %g 秒", due+1, rule.Delays[due]), X: rule.X, Y: rule.Y, ScalePercent: scale, StartedAtMs: nowMs, EndsAtMs: nowMs + 3000, Generation: runtime.bossSkills.Generation, HideCountdown: true}
					if pending.Preview {
						item.PreviewExpiresAtMs = item.EndsAtMs
					}
					runtime.bossSkills.Visible[pending.Key] = bossSkillVisible{Item: item, Source: pending.Source, Preview: pending.Preview}
				}
			}
		}
		if pending.Next < len(pending.Rule.Delays) {
			kept = append(kept, pending)
		}
	}
	runtime.bossSkills.Pending = kept
	for key, visible := range runtime.bossSkills.Visible {
		if visible.Item.EndsAtMs <= nowMs || !visible.Preview && !runtime.bossSkillSourceActive(visible.Source) {
			delete(runtime.bossSkills.Visible, key)
		}
	}
}

func (runtime *nativeReminderRuntime) moveBossSkillPreview(update nativeReminderPositionUpdate) {
	if update.Kind != "mechanic" {
		return
	}
	for index := range runtime.bossSkills.Pending {
		pending := &runtime.bossSkills.Pending[index]
		if pending.Preview && pending.Key == update.ID {
			pending.Rule.X, pending.Rule.Y = update.X, update.Y
		}
	}
	if visible, ok := runtime.bossSkills.Visible[update.ID]; ok && visible.Preview {
		visible.Item.X, visible.Item.Y = update.X, update.Y
		runtime.bossSkills.Visible[update.ID] = visible
	}
}
func (runtime *nativeReminderRuntime) bossSkillOverlays() []nativeBossMechanicOverlayItem {
	result := make([]nativeBossMechanicOverlayItem, 0, len(runtime.bossSkills.Visible))
	for key, visible := range runtime.bossSkills.Visible {
		item := visible.Item
		if !visible.Preview {
			rule := runtime.settings.BossMechanics.SkillRules[key]
			item.X, item.Y = rule.X, rule.Y
		}
		result = append(result, item)
	}
	return result
}

type bossSkillPreviewRequest struct {
	Key    string              `json:"key"`
	Rule   nativeBossSkillRule `json:"rule"`
	Volume int                 `json:"volume"`
	Scale  int                 `json:"scalePercent"`
	Stop   bool                `json:"stop"`
}

func (runtime *nativeReminderRuntime) previewBossSkill(request bossSkillPreviewRequest, now time.Time) {
	kept := runtime.bossSkills.Pending[:0]
	for _, pending := range runtime.bossSkills.Pending {
		if !pending.Preview {
			kept = append(kept, pending)
		}
	}
	runtime.bossSkills.Pending = kept
	for key, visible := range runtime.bossSkills.Visible {
		if visible.Preview {
			delete(runtime.bossSkills.Visible, key)
		}
	}
	if request.Stop {
		return
	}
	runtime.enqueueBossSkill(bossSkillSchedule{Key: request.Key, StartedAtMs: now.UnixMilli(), Rule: normalizeBossSkillRule(request.Rule), Preview: true, Volume: clampNativeReminderInt(request.Volume, 0, 100, 80), Scale: clampNativeReminderInt(request.Scale, 50, 200, 100)})
}
func handleBossSkillPreview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		http.Error(w, "method not allowed", 405)
		return
	}
	var request bossSkillPreviewRequest
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 16384)).Decode(&request) != nil {
		http.Error(w, "invalid preview", 400)
		return
	}
	if _, _, valid := findBossSkill(request.Key); !request.Stop && !valid {
		http.Error(w, "unknown or existing mechanic", 400)
		return
	}
	nativeReminderRuntimeHolder.RLock()
	runtime := nativeReminderRuntimeHolder.runtime
	nativeReminderRuntimeHolder.RUnlock()
	if runtime == nil {
		http.Error(w, "reminder runtime unavailable", 503)
		return
	}
	select {
	case runtime.bossSkillPreviewCh <- request:
		w.WriteHeader(http.StatusNoContent)
	case <-r.Context().Done():
	case <-runtime.ctx.Done():
		http.Error(w, "reminder runtime stopped", 503)
	}
}

// Public execution evidence only. Never infer a cast from damage-only events, CC snapshots,
// synthetic orb events, a matching name, or a player's copy of the same skill.
func (publisher *eventPublisher) publishBossSkillPacket(p *packet.GamePacket) {
	if p == nil {
		return
	}
	if skill, ok := publisher.additionalBossSkillStartup(p); ok {
		publisher.publishBossSkillCast(p, p.Id, skill, 0, true)
		return
	}
	if skill, ok := publisher.mielSkillStartup(p); ok {
		publisher.publishBossSkillCast(p, p.Id, skill, 0, true)
		return
	}
	switch p.Op {
	case packet.OpCode(37011):
		// Brontas's typed movement/attack-start effect, observed in the Oct 20 capture.
		if len(p.Msg) < 4 || p.Msg[0] == nil || p.Msg[1] == nil || p.Msg[2] == nil || p.Msg[3] == nil || p.Msg[0].Type() != packet.MessageElemTypeInt || p.Msg[0].Data().(uint32) != 874 || p.Msg[1].Type() != packet.MessageElemTypeShort || p.Msg[2].Type() != packet.MessageElemTypeByte || p.Msg[2].Data().(uint8) != 2 || p.Msg[3].Type() != packet.MessageElemTypeByte || p.Msg[3].Data().(uint8) != 0 {
			return
		}
		entity := publisher.entityCache[p.Id]
		skill := p.Msg[1].Data().(uint16)
		// 52358/2 is the final charge of the earlier 52358/1 sequence,
		// not a second cast. Its startup is handled above.
		if entity != nil && entity.EntityInfo != nil && entity.RaceId == 7602 && (skill == 52356 || skill == 52360) {
			publisher.publishBossSkillCast(p, p.Id, skill, 0, true)
		}

	case packet.OpCode(45042):
		m := p.Msg
		if !bossSkillMessageTypes(m, packet.MessageElemTypeShort, packet.MessageElemTypeByte,
			packet.MessageElemTypeFloat, packet.MessageElemTypeFloat, packet.MessageElemTypeFloat, packet.MessageElemTypeFloat,
		) || m[0].Data().(uint16) != 52414 || m[1].Data().(uint8) != 0 {
			return
		}
		// The Dec 11 shard's Split Conflict cast precedes its first execution by about 4.1 seconds.
		fragment := publisher.entityCache[p.Id]
		if fragment != nil && fragment.EntityInfo != nil && fragment.RaceId >= 7616 && fragment.RaceId <= 7620 {
			publisher.publishBossSkillCast(p, p.Id, 52414, 0, true)
		}

	case packet.OpCode(0xafe7), packet.OpCode(0xafe8), packet.OpCode(0xafef), packet.OpCode(0xaff0):
		if len(p.Msg) < 2 || p.Msg[0] == nil || p.Msg[1] == nil || p.Msg[0].Type() != packet.MessageElemTypeShort || p.Msg[1].Type() != packet.MessageElemTypeByte || p.Msg[1].Data().(uint8) != 0 {
			return
		}
		publisher.publishBossSkillCast(p, p.Id, p.Msg[0].Data().(uint16), 0, true)
	}
}

// The Oct 20 (7603) and Dec 2 (7615) captures pair these exact startup
// messages with 52402/52404 attacker records 1.5–3.1 seconds later.
// In particular, pose 280/4/Byte(0) followed by 280/5 is the orb mechanism,
// whereas 280/4/Byte(1) is Divine Spear. Never match just marker + step.
func (publisher *eventPublisher) mielSkillStartup(p *packet.GamePacket) (uint16, bool) {
	entity := publisher.entityCache[p.Id]
	if entity == nil || entity.EntityInfo == nil || (entity.RaceId != 7603 && entity.RaceId != 7615) {
		return 0, false
	}
	if p.Op == 28002 && bossSkillMessageTypes(p.Msg, packet.MessageElemTypeInt, packet.MessageElemTypeInt, packet.MessageElemTypeByte, packet.MessageElemTypeShort, packet.MessageElemTypeShort) &&
		p.Msg[0].Data().(uint32) == 280 && p.Msg[1].Data().(uint32) == 4 && p.Msg[2].Data().(uint8) == 1 && p.Msg[3].Data().(uint16) == 0 && p.Msg[4].Data().(uint16) == 0 {
		return 52402, true
	}
	// Phase 1 carries the landing area and wind-up durations on both effect IDs.
	// Phase 3 marks landing.
	if p.Op == 37011 && bossSkillMessageTypes(p.Msg, packet.MessageElemTypeInt, packet.MessageElemTypeInt, packet.MessageElemTypeFloat, packet.MessageElemTypeFloat, packet.MessageElemTypeInt, packet.MessageElemTypeInt, packet.MessageElemTypeInt, packet.MessageElemTypeFloat, packet.MessageElemTypeFloat) &&
		p.Msg[1].Data().(uint32) == 1 {
		effectID := p.Msg[0].Data().(uint32)
		if effectID == 891 || effectID == 892 {
			return 52404, true
		}
	}
	return 0, false
}

func bossSkillMessageTypes(msg packet.Message, types ...packet.MessageElemType) bool {
	if len(msg) != len(types) {
		return false
	}
	for i, typ := range types {
		if msg[i] == nil || msg[i].Type() != typ {
			return false
		}
	}
	return true
}
func (publisher *eventPublisher) publishBossSkillCombat(p *packet.GamePacket, pack *packet.CombatActionPackPacket) {
	if p == nil || pack == nil {
		return
	}
	for _, action := range pack.SubPackets {
		if action == nil || action.Hit != nil || action.Attacker == nil && action.Type&(packet.CombatActionTypeSkillActive|packet.CombatActionTypeSkillSuccess) == 0 {
			continue
		}
		publisher.publishBossSkillCast(p, action.EntityId, action.SkillId, pack.CombatActionId, false)
	}
}

// With no public startup packet, the first attacker execution starts the timer.
// A continuous multi-hit sequence (less than 2 seconds between executions)
// remains one observation. This is deliberately not a wind-up prediction.
type bossSkillEvidence struct {
	LastAtMs   int64
	HeaderAtMs int64
	ActionID   uint32
}

func (publisher *eventPublisher) publishBossSkillCast(p *packet.GamePacket, source uint64, skill uint16, actionID uint32, castHeader bool) {
	entity := publisher.entityCache[source]
	if entity == nil || entity.EntityInfo == nil {
		return
	}
	if _, valid := findBossSkillForRace(entity.RaceId, skill); !valid {
		// Miel's known owned comfort shards can carry her actual skill execution.
		if !nativeUint32Contains([]uint32{7604, 7605, 7606, 7607, 7608, 7616, 7617, 7618, 7619, 7620}, entity.RaceId) {
			return
		}
		source = entity.OwnerId
		entity = publisher.entityCache[source]
		if entity == nil || entity.EntityInfo == nil {
			return
		}
		if _, valid = findBossSkillForRace(entity.RaceId, skill); !valid {
			return
		}
	}
	atMs := p.At.UnixMilli()
	if atMs <= 0 {
		return
	}
	if publisher.bossSkillEvidence == nil {
		publisher.bossSkillEvidence = make(map[string]bossSkillEvidence)
	}
	key := fmt.Sprintf("%d:%d", source, skill)
	previous, exists := publisher.bossSkillEvidence[key]
	if exists && atMs < previous.LastAtMs {
		return
	}
	if !exists && len(publisher.bossSkillEvidence) >= 256 {
		oldestKey := ""
		oldestAt := atMs
		for k, state := range publisher.bossSkillEvidence {
			if state.LastAtMs < oldestAt {
				oldestKey, oldestAt = k, state.LastAtMs
			}
		}
		if oldestKey == "" {
			return
		}
		delete(publisher.bossSkillEvidence, oldestKey)
	}
	next := previous
	next.LastAtMs = atMs
	if castHeader {
		// A fresh startup may immediately follow the previous cast's last
		// impact. Deduplicate against startups, not against that impact.
		mergeWindowMs := int64(500)
		if skill == 52306 && p.Op == 28002 {
			// Petak's pose arrives up to one second after 871/1 on the same charge.
			mergeWindowMs = 1200
		}
		if exists && ((previous.HeaderAtMs > 0 && atMs-previous.HeaderAtMs < mergeWindowMs) ||
			(bossSkillConfirmationWindow(entity.RaceId, skill) == 300000 && atMs-previous.LastAtMs < 500)) {
			return
		}
		next.HeaderAtMs = atMs
		publisher.bossSkillEvidence[key] = next
	} else {
		next.ActionID = actionID
		publisher.bossSkillEvidence[key] = next
		confirmationWindow := bossSkillConfirmationWindow(entity.RaceId, skill)
		if exists && ((actionID != 0 && actionID == previous.ActionID) || atMs-previous.LastAtMs < 2000 || previous.HeaderAtMs > 0 && atMs-previous.HeaderAtMs < confirmationWindow) {
			return
		}
	}
	publisher.publish(&event.EventBossSkillCast{EventBase: event.EventBase{EventId: event.EventIdBossSkillCast, At: p.At.Unix(), Id: strconv.FormatUint(source, 10)}, SkillId: skill, AtMs: atMs})
}
