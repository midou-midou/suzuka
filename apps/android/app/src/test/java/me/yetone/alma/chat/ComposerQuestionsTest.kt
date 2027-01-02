package me.yetone.alma.chat

import me.yetone.alma.networking.PendingQuestion
import me.yetone.alma.networking.UserQuestion
import me.yetone.alma.support.JsonValue
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class ComposerQuestionsTest {
    private fun item(q: String) = UserQuestion(
        id = 0,
        header = "Choice",
        question = q,
        multiSelect = false,
        allowCustomAnswer = true,
        isSecret = false,
        options = listOf(UserQuestion.Option("Option A", "First")),
    )

    private fun req(id: String, thread: String?, empty: Boolean = false) = PendingQuestion(
        requestId = id,
        threadId = thread,
        toolCallId = "call-$id",
        source = "claude",
        questions = if (empty) emptyList() else listOf(item("Question $id")),
    )

    @Test fun aChatShowsItsPendingQuestionsAndSkipsEmptyOnes() {
        val all = listOf(req("other", "t2"), req("empty", "t1", empty = true), req("q1", "t1"), req("q2", "t1"), req("none", null))
        assertEquals(listOf("q1", "q2"), composerQuestions(all, "t1").map { it.requestId })
        assertTrue(composerQuestions(all, "quiet").isEmpty())
    }

    @Test fun ownQuestionsComeBeforeAlsoOfAndNeverDuplicate() {
        val all = listOf(req("bg", "run-1"), req("own", "main"), req("else", "x"))
        assertEquals(listOf("own", "bg"), composerQuestions(all, "main") { it == "run-1" }.map { it.requestId })
        assertEquals(listOf("own"), composerQuestions(all, "main") { it == "main" }.map { it.requestId })
    }

    @Test fun matchesAllCanonicalAndAcpQuestionToolNames() {
        for (name in listOf(
            "AskUserQuestion",
            "ask_user_question",
            "ask_question",
            "ASK_QUESTION",
            "Run ask_question",
            "askuserquestion",
            "ask-user-question",
            "ask_followup_question",
            "requestUserInput",
            "requestuserinput",
        )) {
            assertTrue("expected $name to be recognized", isQuestionToolName(name))
            val part = Part.from(JsonValue.parse("""{"type":"tool-$name","toolCallId":"c1","input":{}}""")!!)
            assertTrue("expected Part(tool-$name).isQuestion", part.isQuestion)
        }
        for (name in listOf(null, "", "Bash", "Read", "Task")) {
            assertFalse("expected $name not to be recognized", isQuestionToolName(name))
        }
    }

    @Test fun parsesRecommendedBadgeWithoutAlteringPlainLabels() {
        assertEquals("Use SQLite" to true, parseRecommendedLabel("Use SQLite (Recommended)"))
        assertEquals("Use SQLite" to true, parseRecommendedLabel("Use SQLite (recommended)"))
        assertEquals("默认方案" to true, parseRecommendedLabel("默认方案（推荐）"))
        assertEquals("默认方案" to true, parseRecommendedLabel("默认方案 (推荐)"))
        assertEquals("Custom option" to false, parseRecommendedLabel("Custom option"))
    }

    @Test fun formatsBulletDescriptionsIntoSingleSummary() {
        assertEquals(
            "Fast startup · Zero setup",
            formatOptionDescription("- Fast startup\n• Zero setup\n"),
        )
        assertEquals("", formatOptionDescription("   "))
        assertEquals("", formatOptionDescription(null))
    }
}
