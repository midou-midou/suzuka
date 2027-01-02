package app

import "testing"

func TestW6IsAskQuestion(t *testing.T) {
	wantTrue := []string{
		"ask_user_question",
		"AskUserQuestion",
		"askuserquestion",
		"ask-user-question",
		"ask_followup_question",
		"ask_question",
		"ASK_QUESTION",
		"Run ask_question",
		"requestUserInput",
		"requestuserinput",
	}
	for _, n := range wantTrue {
		if !w6IsAskQuestion(n) {
			t.Errorf("w6IsAskQuestion(%q) = false, want true", n)
		}
	}
	for _, n := range []string{"", "Bash", "Read", "Task"} {
		if w6IsAskQuestion(n) {
			t.Errorf("w6IsAskQuestion(%q) = true, want false", n)
		}
	}
}
