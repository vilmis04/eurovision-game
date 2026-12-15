package models

import (
	"testing"
	"time"
)

func TestIsVotingOpen(t *testing.T) {
	now := time.Date(2027, 5, 12, 19, 0, 0, 0, time.UTC)

	cases := []struct {
		rule     string
		setting  GameSetting
		expected bool
	}{
		{"active without a deadline is open", GameSetting{IsVotingActive: true}, true},
		{"active before the deadline is open", GameSetting{IsVotingActive: true, VotingEndsAt: new(now.Add(time.Minute))}, true},
		{"active at the deadline is closed", GameSetting{IsVotingActive: true, VotingEndsAt: new(now)}, false},
		{"active after the deadline is closed", GameSetting{IsVotingActive: true, VotingEndsAt: new(now.Add(-time.Minute))}, false},
		{"inactive is closed", GameSetting{VotingEndsAt: new(now.Add(time.Hour))}, false},
	}

	for _, testCase := range cases {
		t.Run(testCase.rule, func(t *testing.T) {
			if isOpen := testCase.setting.IsVotingOpen(now); isOpen != testCase.expected {
				t.Errorf("IsVotingOpen = %v, want %v", isOpen, testCase.expected)
			}
		})
	}
}

func TestIsFinalScored(t *testing.T) {
	now := time.Date(2027, 5, 16, 23, 0, 0, 0, time.UTC)
	scored := []Country{{FinalPoints: new(300)}, {FinalPoints: new(0)}}
	partlyScored := []Country{{FinalPoints: new(300)}, {}}

	cases := []struct {
		rule      string
		setting   GameSetting
		finalists []Country
		expected  bool
	}{
		{"not during the semis", GameSetting{Stage: StageSemi2}, scored, false},
		{"not while final voting is open", GameSetting{Stage: StageFinal, IsVotingActive: true}, scored, false},
		{"not while a finalist lacks points", GameSetting{Stage: StageFinal}, partlyScored, false},
		{"once voting closed and every finalist has points", GameSetting{Stage: StageFinal}, scored, true},
		{"once the deadline passed", GameSetting{Stage: StageFinal, IsVotingActive: true, VotingEndsAt: new(now.Add(-time.Hour))}, scored, true},
	}

	for _, testCase := range cases {
		t.Run(testCase.rule, func(t *testing.T) {
			if isScored := testCase.setting.IsFinalScored(now, testCase.finalists); isScored != testCase.expected {
				t.Errorf("IsFinalScored = %v, want %v", isScored, testCase.expected)
			}
		})
	}
}
