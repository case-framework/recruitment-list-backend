package sync

import (
	"testing"

	studyTypes "github.com/case-framework/case-backend/pkg/study/types"
)

func TestCheckCriteria(t *testing.T) {
	const (
		consentAndEitherRing = `{"operator":"AND","conditions":[
			{"type":"flagHasValue","key":"consent","value":"true"},
			{"operator":"OR","conditions":[
				{"type":"flagHasValue","key":"aEM","value":"likely"},
				{"type":"flagHasValue","key":"kEM","value":"likely"}
			]}
		]}`
		ringOrConsentingAdult = `{"operator":"OR","conditions":[
			{"type":"flagHasValue","key":"aEM","value":"likely"},
			{"operator":"AND","conditions":[
				{"type":"flagHasValue","key":"consent","value":"true"},
				{"type":"flagHasValue","key":"ageCategory","value":"adult"}
			]}
		]}`
		consentAndEmptyGroup = `{"operator":"AND","conditions":[
			{"type":"flagHasValue","key":"consent","value":"true"},
			{"operator":"OR","conditions":[]}
		]}`
		ringOrEmptyGroup = `{"operator":"OR","conditions":[
			{"operator":"AND","conditions":[]},
			{"type":"flagHasValue","key":"aEM","value":"likely"}
		]}`
		ringOrGroupOfEmptyGroups = `{"operator":"OR","conditions":[
			{"operator":"AND","conditions":[{"operator":"AND","conditions":[]}]},
			{"type":"flagHasValue","key":"aEM","value":"likely"}
		]}`
		notQuitted = `{"operator":"AND","conditions":[
			{"type":"flagNotHasValue","key":"followUp","value":"quitted"}
		]}`
	)

	tests := []struct {
		name     string
		criteria string
		flags    map[string]string
		want     bool
	}{
		{"nested OR: one of the group matches", consentAndEitherRing, map[string]string{"consent": "true", "kEM": "likely"}, true},
		{"nested OR: none of the group matches", consentAndEitherRing, map[string]string{"consent": "true"}, false},
		{"nested OR: only the group matches", consentAndEitherRing, map[string]string{"aEM": "likely"}, false},
		{"nested AND: all of the group matches", ringOrConsentingAdult, map[string]string{"consent": "true", "ageCategory": "adult"}, true},
		{"nested AND: part of the group matches", ringOrConsentingAdult, map[string]string{"consent": "true", "ageCategory": "child"}, false},
		{"empty group in AND is skipped", consentAndEmptyGroup, map[string]string{"consent": "true"}, true},
		{"empty group in OR is skipped", ringOrEmptyGroup, map[string]string{"consent": "true"}, false},
		{"group of empty groups is skipped", ringOrGroupOfEmptyGroups, map[string]string{"consent": "true"}, false},
		{"not equal: another value", notQuitted, map[string]string{"followUp": "active"}, true},
		{"not equal: the same value", notQuitted, map[string]string{"followUp": "quitted"}, false},
		{"not equal: no such flag", notQuitted, map[string]string{}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			criteria, err := NewCriteriaGroupFromJSON(tt.criteria)
			if err != nil {
				t.Fatalf("parse criteria: %v", err)
			}
			if got := checkCriteria(criteria, studyTypes.Participant{Flags: tt.flags}); got != tt.want {
				t.Errorf("checkCriteria() = %v, want %v", got, tt.want)
			}
		})
	}
}
