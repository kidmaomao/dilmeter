//go:build windows

package main

import (
	"image"
	"testing"
)

func TestScoreTimerUsesDedicatedRightColumn(t *testing.T) {
	for _, phase := range []string{"cast", "effect"} {
		for _, size := range []int{50, 80, 100, 200} {
			item := nativeBossMechanicOverlayItem{
				SkillID: scorePerformanceSkill, Phase: phase, ScalePercent: size,
				ScoreEstimateMs: 18300, ActorName: "name", SkillName: "score", Name: "+34%",
			}
			width, height := burstPopupDimensions(item)
			canvas := image.NewRGBA(image.Rect(0, 0, width*size/100, height*size/100))
			texts := drawNativeScoreReminder(canvas, item, image.Point{}, 1, 10000)
			if phase == "cast" && len(texts) != 1 || phase == "effect" && len(texts) != 2 {
				t.Fatalf("wrong number of values in %s: %+v", phase, texts)
			}
			timer := texts[len(texts)-1]
			if timer.text != "8.3s" || timer.fontHeight < 26*size/100 || int(timer.rect.Right) > canvas.Bounds().Dx() ||
				int(timer.rect.Left) < 50*size/100 || phase == "effect" && (texts[0].text != "+34%" || texts[0].rect.Bottom > timer.rect.Top) {
				t.Fatalf("invalid score timer at %d%%: %+v", size, texts)
			}
			if phase == "effect" {
				item.ScoreEstimateMs = 0
				untimed := drawNativeScoreReminder(canvas, item, image.Point{}, 1, 10000)
				if len(untimed) != 1 || untimed[0].text != "+34%" || untimed[0].rect.Bottom <= texts[0].rect.Bottom {
					t.Fatal("untimed effect should show a centered percentage only")
				}
			}
		}
	}
}
