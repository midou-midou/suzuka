// Interactive AskUserQuestion cards pinned over the composer: one place, in
// every chat, whichever tool or ACP agent asked (AskUserQuestion, ask_question,
// requestUserInput). Mirrors ComposerApprovals.kt and desktop's msgQuestionCards.

package me.yetone.alma.chat

import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.core.CubicBezierEasing
import androidx.compose.animation.core.tween
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.foundation.layout.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import me.yetone.alma.app.LocalApp
import me.yetone.alma.design.*
import me.yetone.alma.networking.PendingQuestion
import me.yetone.alma.support.Haptics

private val easeOut = CubicBezierEasing(0.23f, 1f, 0.32f, 1f)

/** Questions waiting over the composer of [threadId]: its own requests first,
 *  then those of any chats [alsoOf] names. Empty requests are skipped. */
internal fun composerQuestions(
    all: List<PendingQuestion>,
    threadId: String,
    alsoOf: (String) -> Boolean = { false },
): List<PendingQuestion> {
    val nonEmpty = all.filter { it.questions.isNotEmpty() }
    if (nonEmpty.isEmpty()) return emptyList()
    val (own, others) = nonEmpty.partition { it.threadId == threadId }
    return own + others.filter { q -> q.threadId?.let(alsoOf) == true }
}

@Composable
fun ComposerQuestions(threadId: String, modifier: Modifier = Modifier) {
    val app = LocalApp.current ?: return
    val waiting = app.composerQuestions(threadId)
    var last by remember { mutableStateOf<PendingQuestion?>(null) }
    waiting.firstOrNull()?.let { last = it }
    AnimatedVisibility(
        waiting.isNotEmpty(),
        enter = fadeIn(tween(200, easing = easeOut)),
        exit = fadeOut(tween(150, easing = easeOut)),
    ) {
        val q = last ?: return@AnimatedVisibility
        val elsewhere = q.threadId?.takeIf { it != threadId }
        val more = waiting.size - 1
        Column(modifier, verticalArrangement = Arrangement.spacedBy(6.dp)) {
            if (elsewhere != null || more > 0) {
                Row(
                    Modifier.pressable(enabled = elsewhere != null) {
                        Haptics.selection()
                        elsewhere?.let { app.open(it, push = true) }
                    }.padding(horizontal = 4.dp),
                    verticalAlignment = Alignment.CenterVertically,
                    horizontalArrangement = Arrangement.spacedBy(4.dp),
                ) {
                    if (elsewhere != null) {
                        val title = app.threads.firstOrNull { it.id == elsewhere }?.displayTitle?.takeIf { it.isNotEmpty() }
                            ?: "Session"
                        T(title, IosFont.footnote, Theme.Text.secondary, Modifier.weight(1f, fill = false), maxLines = 1)
                    }
                    if (more > 0) T("+$more", IosFont.footnote, Theme.Text.secondary, maxLines = 1)
                    if (elsewhere != null) Sym("chevron.right", 8.dp, Theme.Text.secondary.copy(alpha = 0.7f))
                }
            }
            key(q.requestId) { PendingQuestionCard(q) }
        }
    }
}
