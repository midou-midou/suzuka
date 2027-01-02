package app

import "strings"

// w6IsAskQuestion is normalizeToolName(n) === 'ask_user_question' for
// the registry's aliases (toolRegistry.ts): askuserquestion,
// ask-user-question, ask_followup_question, plus ACP agents' ask_question
// and requestUserInput, matched lowercased.
func w6IsAskQuestion(n string) bool {
	s := strings.ToLower(strings.TrimSpace(n))
	s = strings.TrimSpace(strings.TrimPrefix(s, "run "))
	switch s {
	case "ask_user_question", "askuserquestion", "ask-user-question", "ask_followup_question", "ask_question", "requestuserinput":
		return true
	}
	return false
}
