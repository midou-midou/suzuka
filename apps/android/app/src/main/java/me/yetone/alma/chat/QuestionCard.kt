// AskUserQuestion, phone edition. While the computer is blocked the card is
// live (pinned over the composer in ChatView via ComposerQuestions, or inline
// on subagent pages without a composer): tap options to select, page through
// multi-question prompts, type a custom answer, then tap Submit or Skip.
// Afterwards the tool row shows what was chosen, read from the tool part, so
// history reads the same after a reload as it did in the moment.
// Port of Chat/QuestionCard.swift + desktop's msgQuestionCard.

package me.yetone.alma.chat

import androidx.compose.animation.animateColorAsState
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.foundation.verticalScroll
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.focus.onFocusChanged
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.platform.LocalFocusManager
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.text.input.VisualTransformation
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import kotlinx.coroutines.launch
import me.yetone.alma.app.LocalApp
import me.yetone.alma.design.*
import me.yetone.alma.networking.PendingQuestion
import me.yetone.alma.networking.QuestionAnswer
import me.yetone.alma.networking.UserQuestion
import me.yetone.alma.support.Haptics

@Composable
fun QuestionCard(part: Part) {
    val app = LocalApp.current ?: return
    val hasComposerSurface = LocalThread.current != null
    val hint = part.threadIdHint
    val mine = if (!hint.isNullOrEmpty()) app.pendingQuestions(hint) else app.pendingQuestions
    val pending: PendingQuestion? = run {
        mine.firstOrNull { it.toolCallId != null && it.toolCallId == part.toolCallId }?.let { return@run it }
        if (part.state == "output-available" || part.state == "output-error") return@run null
        val firstText = part.input["questions"]?.get(0)?.get("question")?.string
        mine.firstOrNull { it.questions.firstOrNull()?.question == firstText }
    }
    // In a full chat, ComposerQuestions pins the interactive card above the
    // composer so it is always reachable regardless of scroll or tool name;
    // avoid rendering a duplicate interactive card inside the message row.
    if (pending != null && !hasComposerSurface) PendingQuestionCard(pending) else AnsweredQuestionCard(part)
}

private val recommendedSuffixes = listOf(
    "(Recommended)",
    "(recommended)",
    "（推荐）",
    "(推荐)",
    "（推薦）",
    "（おすすめ）",
    "(おすすめ)",
)

/** Strips a trailing recommended marker for display, keeping the raw label for submission. */
internal fun parseRecommendedLabel(label: String): Pair<String, Boolean> {
    val trimmed = label.trim()
    for (suffix in recommendedSuffixes) {
        if (trimmed.endsWith(suffix)) {
            return trimmed.removeSuffix(suffix).trim() to true
        }
    }
    return label to false
}

/** Normalizes option description bullets into concise lines. */
internal fun formatOptionDescription(desc: String?): String {
    if (desc.isNullOrBlank()) return ""
    val parts = desc.lines().mapNotNull { raw ->
        var line = raw.trim()
        for (prefix in listOf("- ", "• ", "* ", "· ")) {
            if (line.startsWith(prefix)) {
                line = line.removePrefix(prefix).trim()
                break
            }
        }
        line.ifEmpty { null }
    }
    return parts.joinToString(" · ")
}

// MARK: - Live

@Composable
fun PendingQuestionCard(request: PendingQuestion) {
    val app = LocalApp.current ?: return
    val scope = rememberCoroutineScope()
    val total = request.questions.size
    if (total == 0) return

    var answers by remember(request.requestId) { mutableStateOf(List(total) { QuestionAnswer() }) }
    var pageIdx by remember(request.requestId) { mutableIntStateOf(0) }
    var folded by remember(request.requestId) { mutableStateOf(false) }
    var sending by remember(request.requestId) { mutableStateOf(false) }

    val idx = pageIdx.coerceIn(0, total - 1)
    val current = request.questions[idx]
    val currentAnswer = answers.getOrElse(idx) { QuestionAnswer() }
    val currentAnswered = currentAnswer.isAnswered
    val allAnswered = answers.size == total && answers.all { it.isAnswered }
    val isLast = idx == total - 1

    val reduceMotion = LocalReduceMotion.current || plainEffects
    fun submit(actionAnswers: List<QuestionAnswer>?) {
        if (sending) return
        sending = true
        Haptics.impact(if (actionAnswers == null) Haptics.Impact.Light else Haptics.Impact.Rigid)
        scope.launch {
            try {
                Hitstop.commit(reduceMotion)
                app.answerQuestion(request, actionAnswers)
            } finally {
                sending = false
            }
        }
    }

    val shape = RoundedCornerShape(16.dp)
    if (folded) {
        Row(
            Modifier.fillMaxWidth().clip(shape).background(Theme.Surface.code)
                .border(1.dp, Theme.accent.copy(alpha = 0.35f), shape)
                .pressableRow { Haptics.selection(); folded = false }
                .padding(horizontal = 14.dp, vertical = 11.dp),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(8.dp),
        ) {
            Sym("text.bubble", IosFont.footnote, Theme.accent)
            val summary = current.question.ifBlank { current.header.ifBlank { "Waiting…" } }
            T(summary, IosFont.subheadline.medium, Theme.Text.primary, Modifier.weight(1f), maxLines = 1)
            if (total > 1) {
                T("${idx + 1}/$total", IosFont.caption2.copy(fontFeatureSettings = "tnum"), Sys.tertiaryLabel)
            }
            T("Answer", IosFont.footnote.semibold, Theme.accent)
            Sym("chevron.up", 10.dp, Theme.accent)
        }
        return
    }

    Column(
        Modifier.fillMaxWidth().clip(shape).background(Theme.Surface.code)
            .border(1.dp, Theme.accent.copy(alpha = 0.35f), shape),
    ) {
        // Card header: who asks, topic chip, progress counter, dismiss button.
        Row(
            Modifier.fillMaxWidth().padding(start = 14.dp, end = 10.dp, top = 10.dp, bottom = 8.dp),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(8.dp),
        ) {
            T("Suzuka", IosFont.footnote.semibold, Theme.Text.primary)
            if (current.header.isNotEmpty() && current.header != current.question) {
                HeaderChip(current.header)
            }
            Spacer(Modifier.weight(1f))
            if (total > 1) {
                T("${idx + 1}/$total", IosFont.caption2.copy(fontFeatureSettings = "tnum"), Sys.tertiaryLabel)
            }
            Box(
                Modifier.size(28.dp).clip(CircleShape)
                    .pressable(enabled = !sending) { submit(null) },
                contentAlignment = Alignment.Center,
            ) {
                Sym("xmark", 12.dp, Sys.secondaryLabel)
            }
        }
        Hairline(Modifier.padding(horizontal = 14.dp))

        // Active question page with bounded scrollable options area.
        QuestionBlock(
            question = current,
            answer = currentAnswer,
            onAnswer = { v ->
                if (idx in answers.indices) {
                    answers = answers.toMutableList().also { it[idx] = v }
                }
            },
        )

        // Footer: Later / Skip on the left; Previous + Next/Submit on the right.
        Row(
            Modifier.fillMaxWidth().padding(start = 14.dp, end = 14.dp, top = 8.dp, bottom = 12.dp),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(12.dp),
        ) {
            Row(
                Modifier.pressable(enabled = !sending) { Haptics.selection(); folded = true },
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.spacedBy(4.dp),
            ) {
                Sym("clock", 12.dp, Sys.secondaryLabel)
                T("Later", IosFont.subheadline.medium, Sys.secondaryLabel)
            }
            T("Skip", IosFont.subheadline.medium, Sys.secondaryLabel, Modifier.pressable(enabled = !sending) { submit(null) })
            Spacer(Modifier.weight(1f))
            if (idx > 0) {
                Row(
                    Modifier.height(34.dp).clip(CircleShape)
                        .background(Theme.Surface.background.copy(alpha = 0.7f))
                        .pressable(enabled = !sending) { Haptics.selection(); pageIdx = (idx - 1).coerceAtLeast(0) }
                        .padding(horizontal = 10.dp),
                    verticalAlignment = Alignment.CenterVertically,
                    horizontalArrangement = Arrangement.spacedBy(3.dp),
                ) {
                    Sym("chevron.left", 10.dp, Theme.Text.primary)
                    T("Previous question", IosFont.footnote.medium, Theme.Text.primary)
                }
            }
            val primaryEnabled = !sending && currentAnswered && (!isLast || allAnswered)
            val bg by animateColorAsState(
                if (primaryEnabled) Theme.accent else Theme.Palette.mutedForeground.copy(alpha = 0.35f),
                Motion.snappy(),
                label = "submit",
            )
            Row(
                Modifier.height(34.dp).clip(CircleShape).background(bg)
                    .pressable(enabled = primaryEnabled) {
                        if (!isLast) {
                            Haptics.selection()
                            pageIdx = (idx + 1).coerceAtMost(total - 1)
                        } else {
                            submit(answers)
                        }
                    }
                    .padding(horizontal = 16.dp),
                horizontalArrangement = Arrangement.spacedBy(6.dp),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                if (sending) Spinner(SpinnerSize.mini, Color.White)
                T(if (isLast) "Submit" else "Next question", IosFont.subheadline.semibold, Color.White)
            }
        }
    }
}

@Composable
private fun QuestionBlock(question: UserQuestion, answer: QuestionAnswer, onAnswer: (QuestionAnswer) -> Unit) {
    var customFocused by remember { mutableStateOf(false) }
    val focusManager = LocalFocusManager.current
    val focusRequester = remember { FocusRequester() }
    val scroll = rememberScrollState()

    fun toggle(label: String) {
        Haptics.selection()
        if (question.multiSelect) {
            val sel = answer.selected.toMutableList()
            if (!sel.remove(label)) sel.add(label)
            onAnswer(answer.copy(selected = sel))
        } else {
            val sel = if (answer.selected == listOf(label)) emptyList() else listOf(label)
            if (sel.isNotEmpty()) {
                onAnswer(answer.copy(selected = sel, custom = ""))
                focusManager.clearFocus()
            } else {
                onAnswer(answer.copy(selected = sel))
            }
        }
    }

    Column(
        Modifier.fillMaxWidth().padding(start = 14.dp, end = 14.dp, top = 11.dp, bottom = 6.dp),
        verticalArrangement = Arrangement.spacedBy(10.dp),
    ) {
        T(question.question, IosFont.body.semibold, Theme.Text.primary)
        Column(
            Modifier.fillMaxWidth().heightIn(max = 280.dp).verticalScroll(scroll),
            verticalArrangement = Arrangement.spacedBy(6.dp),
        ) {
            question.options.forEachIndexed { index, o ->
                OptionRow(
                    number = index + 1,
                    option = o,
                    multi = question.multiSelect,
                    checked = answer.selected.contains(o.label),
                ) { toggle(o.label) }
            }
            if (question.allowCustomAnswer) {
                val written = answer.custom.isNotBlank()
                val customBorder by animateColorAsState(
                    when {
                        written -> Theme.accent
                        customFocused -> Theme.accent.copy(alpha = 0.55f)
                        else -> Color.Transparent
                    },
                    Motion.snappy(),
                    label = "custom-border",
                )
                Row(
                    Modifier.fillMaxWidth().clip(RoundedCornerShape(10.dp))
                        .background(if (written) Theme.accent.copy(alpha = 0.08f) else Theme.Surface.background.copy(alpha = 0.65f))
                        .border(1.dp, customBorder, RoundedCornerShape(10.dp))
                        .padding(horizontal = 10.dp, vertical = 9.dp),
                    horizontalArrangement = Arrangement.spacedBy(10.dp),
                    verticalAlignment = Alignment.CenterVertically,
                ) {
                    OptionBadge(number = question.options.size + 1, multi = false, checked = written)
                    Box(Modifier.weight(1f), contentAlignment = Alignment.CenterStart) {
                        if (answer.custom.isEmpty()) T("Something else…", IosFont.subheadline, Sys.tertiaryLabel, maxLines = 1)
                        BasicTextField(
                            value = answer.custom,
                            onValueChange = { v ->
                                // Typing an answer of your own clears a single-choice pick.
                                onAnswer(if (v.isNotEmpty() && !question.multiSelect) answer.copy(custom = v, selected = emptyList()) else answer.copy(custom = v))
                            },
                            modifier = Modifier.fillMaxWidth().focusRequester(focusRequester).onFocusChanged { customFocused = it.isFocused },
                            textStyle = IosFont.subheadline.copy(color = Theme.Text.primary),
                            cursorBrush = SolidColor(Theme.accent),
                            singleLine = question.isSecret,
                            minLines = 1,
                            maxLines = if (question.isSecret) 1 else 4,
                            visualTransformation = if (question.isSecret) PasswordVisualTransformation() else VisualTransformation.None,
                        )
                    }
                }
            }
        }
    }
}

@Composable
private fun OptionBadge(number: Int, multi: Boolean, checked: Boolean) {
    val shape = if (multi) RoundedCornerShape(5.dp) else RoundedCornerShape(6.dp)
    val stroke by animateColorAsState(
        if (checked) Theme.accent else Sys.secondaryLabel.let { it.copy(alpha = it.alpha * 0.45f) },
        Motion.snappy(),
        label = "badge-stroke",
    )
    val fill by animateColorAsState(if (checked) Theme.accent else Color.Transparent, Motion.snappy(), label = "badge-fill")
    Box(
        Modifier.padding(top = 1.dp).size(20.dp).clip(shape).background(fill).border(1.25.dp, stroke, shape),
        contentAlignment = Alignment.Center,
    ) {
        if (checked && multi) {
            Sym("checkmark", sysFont(10, FontWeight.Bold), Color.White)
        } else {
            T(
                number.toString(),
                IosFont.caption2.semibold.copy(fontFeatureSettings = "tnum"),
                if (checked) Color.White else Sys.secondaryLabel,
            )
        }
    }
}

@Composable
private fun OptionRow(number: Int, option: UserQuestion.Option, multi: Boolean, checked: Boolean, toggle: () -> Unit) {
    val (displayLabel, recommended) = remember(option.label) { parseRecommendedLabel(option.label) }
    val formattedDesc = remember(option.description) { formatOptionDescription(option.description) }
    val rowBg by animateColorAsState(
        if (checked) Theme.accent.copy(alpha = 0.12f) else Theme.Surface.background.copy(alpha = 0.65f),
        Motion.snappy(),
        label = "opt-bg",
    )
    val rowBorder by animateColorAsState(
        if (checked) Theme.accent else Color.Transparent,
        Motion.snappy(),
        label = "opt-border",
    )
    Row(
        Modifier.fillMaxWidth().clip(RoundedCornerShape(10.dp))
            .background(rowBg)
            .border(1.dp, rowBorder, RoundedCornerShape(10.dp))
            .pressableRow { toggle() }
            .padding(horizontal = 10.dp, vertical = 9.dp),
        horizontalArrangement = Arrangement.spacedBy(10.dp),
        verticalAlignment = Alignment.Top,
    ) {
        OptionBadge(number = number, multi = multi, checked = checked)
        Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(3.dp)) {
            Row(
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.spacedBy(6.dp),
            ) {
                T(
                    displayLabel,
                    if (checked) IosFont.subheadline.semibold else IosFont.subheadline.medium,
                    Theme.Text.primary,
                    Modifier.weight(1f, fill = false),
                )
                if (recommended) {
                    Row(
                        Modifier.clip(CircleShape).background(Theme.accent.copy(alpha = 0.14f))
                            .padding(horizontal = 6.dp, vertical = 2.dp),
                        verticalAlignment = Alignment.CenterVertically,
                        horizontalArrangement = Arrangement.spacedBy(3.dp),
                    ) {
                        Sym("sparkles", 9.dp, Theme.accent)
                        T("Recommended", IosFont.caption2.semibold, Theme.accent)
                    }
                }
            }
            if (formattedDesc.isNotEmpty()) {
                T(formattedDesc, IosFont.footnote, Sys.secondaryLabel)
            }
        }
    }
}

@Composable
private fun HeaderChip(text: String) {
    T(
        text.uppercase(),
        IosFont.caption2.semibold.copy(letterSpacing = 0.6.sp),
        Theme.accent,
        Modifier.clip(CircleShape).background(Theme.accent.copy(alpha = 0.12f)).padding(horizontal = 7.dp, vertical = 3.dp),
    )
}

// MARK: - Answered

@Composable
fun AnsweredQuestionCard(part: Part) {
    class Row(val id: Int, val header: String, val question: String, val answer: String?)

    val skipped = part.state == "output-error" || (part.output["skipped"]?.bool ?: false)
    val waiting = part.state != "output-available" && part.state != "output-error"
    val rows: List<Row> = run {
        val answers = part.output["answers"]?.obj ?: emptyMap()
        (part.input["questions"]?.array ?: emptyList()).mapIndexed { i, q ->
            val text = q["question"]?.string ?: q["prompt"]?.string ?: ""
            val a = answers[text]?.string
            Row(i, q["header"]?.string ?: "", text, if (a.isNullOrEmpty()) null else a)
        }
    }

    Column(
        Modifier.fillMaxWidth().clip(RoundedCornerShape(16.dp)).background(Theme.Surface.code).padding(vertical = 2.dp),
    ) {
        if (rows.isEmpty() && waiting) {
            androidx.compose.foundation.layout.Row(
                Modifier.fillMaxWidth().padding(horizontal = 14.dp, vertical = 10.dp),
                horizontalArrangement = Arrangement.spacedBy(6.dp),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Spinner(SpinnerSize.mini)
                T("Waiting…", IosFont.subheadline, Sys.secondaryLabel)
            }
        }
        rows.forEach { r ->
            Column(
                Modifier.fillMaxWidth().padding(horizontal = 14.dp, vertical = 10.dp),
                verticalArrangement = Arrangement.spacedBy(6.dp),
            ) {
                androidx.compose.foundation.layout.Row(verticalAlignment = Alignment.CenterVertically) {
                    if (r.header.isNotEmpty()) HeaderChip(r.header)
                    Spacer(Modifier.weight(1f))
                    if (r.id == 0) {
                        if (waiting) {
                            androidx.compose.foundation.layout.Row(
                                horizontalArrangement = Arrangement.spacedBy(5.dp),
                                verticalAlignment = Alignment.CenterVertically,
                            ) {
                                Spinner(SpinnerSize.mini)
                                T("Waiting…", IosFont.caption2, Sys.secondaryLabel)
                            }
                        } else if (skipped) {
                            T(
                                "Skipped", IosFont.caption2.medium, Sys.secondaryLabel,
                                Modifier.clip(CircleShape).background(Sys.secondaryLabel.let { it.copy(alpha = it.alpha * 0.12f) })
                                    .padding(horizontal = 7.dp, vertical = 3.dp),
                            )
                        }
                    }
                }
                if (r.question.isNotEmpty()) {
                    T(r.question, IosFont.subheadline.pitch(20.sp), Sys.secondaryLabel)
                }
                val a = r.answer
                if (a != null) {
                    androidx.compose.foundation.layout.Row(horizontalArrangement = Arrangement.spacedBy(6.dp), verticalAlignment = Alignment.Top) {
                        Sym("checkmark", IosFont.caption.bold, Theme.accent, Modifier.padding(top = 2.dp))
                        T(a, IosFont.body.medium, Theme.Text.primary)
                    }
                } else if (!waiting) {
                    T("No answer", IosFont.subheadline, Sys.tertiaryLabel)
                }
            }
            if (r.id != rows.size - 1) Hairline(Modifier.padding(horizontal = 14.dp))
        }
    }
}

/** `Part.questionToolNames` — canonical + ACP / agent aliases. */
val questionToolNames: Set<String> = setOf(
    "AskUserQuestion",
    "ask_user_question",
    "ask_question",
    "askuserquestion",
    "ask-user-question",
    "ask_followup_question",
    "requestUserInput",
    "requestuserinput",
)

private val questionToolNamesLower: Set<String> = questionToolNames.mapTo(HashSet()) { it.lowercase() }

internal fun isQuestionToolName(name: String?): Boolean {
    val trimmed = name?.trim()?.lowercase() ?: return false
    if (trimmed.isEmpty()) return false
    if (trimmed in questionToolNamesLower) return true
    val withoutRun = trimmed.removePrefix("run ").trim()
    return withoutRun in questionToolNamesLower
}

val Part.isQuestion: Boolean get() = isTool && isQuestionToolName(toolName)
