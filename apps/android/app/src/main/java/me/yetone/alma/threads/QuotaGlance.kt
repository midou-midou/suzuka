// Desktop-pinned (and default) quota balance pill + detail sheet on the thread list.
// Mirrors desktop internal/app/quota_glance.go using only cached desktop quota data.

package me.yetone.alma.threads

import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.ColorFilter
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import me.yetone.alma.R
import me.yetone.alma.design.*
import me.yetone.alma.networking.QuotaAccount
import me.yetone.alma.networking.QuotaWindow
import java.time.Duration
import java.time.Instant
import java.time.ZoneId
import java.time.format.DateTimeFormatter
import java.util.Locale
import kotlin.math.roundToInt

data class QuotaLeft(val left: Double, val window: QuotaWindow)

data class QuotaPick(
    val key: String,
    val account: QuotaAccount,
    val window: QuotaWindow? = null,
    val text: String,
    val tag: String = "",
    val low: Boolean = false,
)

object QuotaGlance {
    const val PIN_SEP = "::"
    const val LOW_THRESHOLD = 10.0

    fun vendor(q: QuotaAccount): String = when (val p = q.provider.lowercase(Locale.ROOT)) {
        "claude", "anthropic", "claude-subscription" -> "claude"
        "codex", "openai", "chatgpt" -> "codex"
        "agy", "agy-cli", "agy-tui", "antigravity" -> "agy"
        "grok", "xai" -> "grok"
        "opencode", "opencode-go", "opencode-zen" -> "opencode"
        else -> p
    }

    fun order(all: List<QuotaAccount>): List<QuotaAccount> {
        val rank = linkedMapOf("claude" to 0, "codex" to 1, "agy" to 2)
        for (a in all) {
            val v = vendor(a)
            if (v !in rank) rank[v] = rank.size
        }
        return all.sortedBy { rank[vendor(it)] ?: Int.MAX_VALUE }
    }

    /** Tightest numeric window of the group with the most left, ignoring single-model
     *  windows ("7 days · Opus") unless no other window exists. */
    fun left(q: QuotaAccount): QuotaLeft? {
        val groups = ArrayList<String>()
        val least = HashMap<String, QuotaLeft>()
        for (pass in 0..1) {
            if (groups.isNotEmpty()) break
            for (w in q.windows) {
                if (w.text.isNotEmpty() || w.unlimited || (pass == 0 && " · " in w.name)) continue
                val l = (100.0 - w.used).coerceIn(0.0, 100.0)
                val prev = least[w.group]
                if (prev == null) {
                    groups.add(w.group)
                    least[w.group] = QuotaLeft(l, w)
                } else if (l < prev.left) {
                    least[w.group] = QuotaLeft(l, w)
                }
            }
        }
        var best: QuotaLeft? = null
        for (g in groups) {
            val cur = least[g] ?: continue
            if (best == null || cur.left > best.left) best = cur
        }
        return best
    }

    fun pctText(left: Double): String = "${left.coerceIn(0.0, 100.0).roundToInt()}%"

    fun figure(q: QuotaAccount): Pair<String, Boolean> {
        val l = left(q)
        if (l != null) return pctText(l.left) to (l.left <= LOW_THRESHOLD)
        return q.balance to false
    }

    fun windowLeftLabel(w: QuotaWindow): String {
        if (w.text.isNotEmpty()) return w.text
        if (w.unlimited) return w.display.ifEmpty { "∞" }
        return pctText(100.0 - w.used)
    }

    fun windowFigure(w: QuotaWindow): Pair<String, Boolean> {
        if (w.text.isEmpty() && !w.unlimited) {
            val l = (100.0 - w.used).coerceIn(0.0, 100.0)
            return pctText(l) to (l <= LOW_THRESHOLD)
        }
        return windowLeftLabel(w) to false
    }

    fun windowPinId(accountId: String, w: QuotaWindow): String =
        "$accountId$PIN_SEP${w.group}$PIN_SEP${w.name}"

    fun shortGroup(group: String): String {
        val trimmed = group.trim()
        val idx = trimmed.indexOf(' ')
        return if (idx > 0) trimmed.substring(0, idx) else trimmed
    }

    fun shortWindow(w: QuotaWindow): String {
        val sep = w.name.indexOf(" · ")
        if (sep >= 0) {
            val rest = w.name.substring(sep + 3)
            if (rest.isNotEmpty()) return rest
        }
        return when (w.name) {
            "5 hours" -> "5h"
            "7 days", "Weekly" -> "7d"
            "Month", "Monthly" -> "1m"
            else -> windowDisplayName(w)
        }
    }

    fun windowDisplayName(w: QuotaWindow): String =
        if (w.group.isNotEmpty()) "${w.group} · ${w.name}" else w.name

    fun shortTag(w: QuotaWindow, peers: List<QuotaWindow>): String {
        if (peers.size < 2) return ""
        var diffGroup = false
        var diffName = false
        for (other in peers) {
            if (other.group != w.group) diffGroup = true
            if (other.name != w.name) diffName = true
        }
        return when {
            diffGroup && diffName -> {
                val g = shortGroup(w.group)
                val n = shortWindow(w)
                if (g.isEmpty()) n else "$g $n"
            }
            diffGroup -> shortGroup(w.group).ifEmpty { shortWindow(w) }
            else -> shortWindow(w)
        }
    }

    /** Default per-vendor pick when no pins match (matches desktop quotaChosen). */
    fun chosen(list: List<QuotaAccount>, pins: List<String>): List<QuotaAccount> {
        if (pins.isNotEmpty()) {
            val pinned = list.filter { q -> figure(q).first.isNotEmpty() && q.id in pins }
            if (pinned.isNotEmpty()) return pinned
        }
        val out = ArrayList<QuotaAccount>()
        val at = HashMap<String, Int>()
        for (q in list) {
            val l = left(q) ?: continue // bare balance only when explicitly pinned
            val v = vendor(q)
            val idx = at[v]
            if (idx == null) {
                at[v] = out.size
                out.add(q)
            } else {
                val prev = left(out[idx])?.left ?: -1.0
                if (l.left > prev) out[idx] = q
            }
        }
        return out
    }

    /** Resolves pinned accounts/windows if any match, otherwise desktop's default per-vendor picks. */
    fun picks(list: List<QuotaAccount>, pins: List<String>): List<QuotaPick> {
        if (pins.isNotEmpty()) {
            val out = ArrayList<QuotaPick>()
            val acctWinIdx = HashMap<String, MutableList<Int>>()
            for (q in list) {
                if (q.id in pins) {
                    val (text, low) = figure(q)
                    if (text.isNotEmpty()) {
                        out.add(QuotaPick(key = q.id, account = q, text = text, low = low))
                    }
                }
                for (w in q.windows) {
                    val id = windowPinId(q.id, w)
                    if (id !in pins) continue
                    val (text, low) = windowFigure(w)
                    if (text.isNotEmpty()) {
                        acctWinIdx.getOrPut(q.id) { ArrayList() }.add(out.size)
                        out.add(QuotaPick(key = id, account = q, window = w, text = text, low = low))
                    }
                }
            }
            if (out.isNotEmpty()) {
                for (idxs in acctWinIdx.values) {
                    if (idxs.size < 2) continue
                    val peers = idxs.mapNotNull { out[it].window }
                    for (idx in idxs) {
                        val win = out[idx].window ?: continue
                        out[idx] = out[idx].copy(tag = shortTag(win, peers))
                    }
                }
                return out
            }
        }
        return chosen(list, emptyList()).mapNotNull { q ->
            val (text, low) = figure(q)
            if (text.isEmpty()) null else QuotaPick(key = q.id, account = q, text = text, low = low)
        }
    }

    fun formatResetTime(iso: String, now: Instant = Instant.now()): String {
        if (iso.isEmpty()) return ""
        val t = runCatching { Instant.parse(iso) }.getOrNull() ?: return iso
        val local = t.atZone(ZoneId.systemDefault())
        return if (Duration.between(now, t) < Duration.ofHours(24)) {
            DateTimeFormatter.ofPattern("HH:mm").format(local)
        } else {
            DateTimeFormatter.ofPattern("MM/dd").format(local)
        }
    }
}

@Composable
private fun QuotaVendorIcon(q: QuotaAccount, size: Dp, tint: Color) {
    val res = when (QuotaGlance.vendor(q)) {
        "claude" -> R.drawable.agent_claude
        "codex" -> R.drawable.agent_codex
        "agy" -> R.drawable.agent_agy
        "grok" -> R.drawable.agent_grok
        "opencode" -> R.drawable.agent_opencode
        "devin" -> R.drawable.agent_devin
        else -> null
    }
    if (res != null) {
        Image(
            painter = painterResource(res),
            contentDescription = null,
            modifier = Modifier.size(size),
            colorFilter = ColorFilter.tint(tint),
        )
    } else {
        Sym("gauge.medium", size, tint)
    }
}

/** Floating glass capsule on the thread list bottom bar, styled identically to Settings & New Chat. */
@Composable
fun QuotaFloatingButton(
    picks: List<QuotaPick>,
    modifier: Modifier = Modifier,
    onClick: () -> Unit,
) {
    val summary = picks.joinToString(", ") { pk ->
        val label = if (pk.tag.isNotEmpty()) "${pk.account.name} ${pk.tag}" else pk.account.name
        "$label ${pk.text}"
    }
    Row(
        modifier = modifier
            .height(44.dp)
            .floatingChrome(CircleShape)
            .pressable(onClick = onClick)
            .horizontalScroll(rememberScrollState())
            .padding(horizontal = 13.dp)
            .semantics { contentDescription = "Quota left: $summary" },
        horizontalArrangement = Arrangement.spacedBy(10.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        for (pk in picks) {
            val staleAlpha = if (pk.account.asOf.isNotEmpty()) 0.55f else 1f
            val fg = if (pk.low) Sys.red else Theme.Text.primary
            val iconTint = if (pk.low) Sys.red else Theme.Text.secondary
            Row(
                modifier = Modifier.alpha(staleAlpha),
                horizontalArrangement = Arrangement.spacedBy(4.dp),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                QuotaVendorIcon(pk.account, 13.dp, iconTint)
                if (pk.tag.isNotEmpty()) {
                    T(
                        pk.tag,
                        IosFont.caption2.copy(fontSize = 10.sp),
                        Theme.Text.secondary,
                        maxLines = 1,
                    )
                }
                T(
                    pk.text,
                    IosFont.footnote.copy(
                        fontSize = 12.sp,
                        fontWeight = FontWeight.Medium,
                        fontFeatureSettings = "tnum",
                    ),
                    fg,
                    maxLines = 1,
                )
            }
        }
    }
}

/** Detail sheet showing all cached desktop quota accounts and windows (read-only cache). */
@Composable
fun QuotaDetailSheet(
    accounts: List<QuotaAccount>,
    pins: List<String>,
    onDismiss: () -> Unit,
) {
    val pinSet = pins.toSet()
    IosSheet(onDismiss, background = Theme.Surface.grouped, medium = true) {
        NavBar(
            title = { NavTitle("Quota left") },
            trailing = { NavTextButton("Done", weight = FontWeight.SemiBold) { onDismiss() } },
        )
        Column(
            Modifier
                .fillMaxWidth()
                .verticalScroll(rememberScrollState())
                .padding(top = 8.dp)
                .iosBottomSafeArea(),
        ) {
            if (accounts.isEmpty()) {
                IosSection {
                    IosRow(separator = false) {
                        T("No cached quota data from desktop yet.", IosFont.subheadline, Theme.Text.secondary)
                    }
                }
            } else {
                for (q in accounts) {
                    val acctPinned = q.id in pinSet
                    val subtitle = listOfNotNull(
                        q.account.takeIf { it.isNotEmpty() },
                        q.plan.takeIf { it.isNotEmpty() },
                    ).joinToString(" · ")
                    IosSection {
                        // Account header row
                        IosRow(separator = q.windows.isNotEmpty() || q.asOf.isNotEmpty()) {
                            QuotaVendorIcon(q, 18.dp, Theme.Text.secondary)
                            Spacer(Modifier.width(10.dp))
                            Column(Modifier.weight(1f)) {
                                T(q.name, IosFont.body.semibold, Theme.Text.primary, maxLines = 1, overflow = TextOverflow.Ellipsis)
                                if (subtitle.isNotEmpty()) {
                                    T(subtitle, IosFont.footnote, Theme.Text.secondary, maxLines = 1, overflow = TextOverflow.Ellipsis)
                                }
                            }
                            if (q.balance.isNotEmpty()) {
                                Spacer(Modifier.width(8.dp))
                                T(
                                    q.balance,
                                    IosFont.subheadline.copy(fontWeight = FontWeight.Medium, fontFeatureSettings = "tnum"),
                                    Theme.Text.primary,
                                    maxLines = 1,
                                )
                            }
                            if (acctPinned) {
                                Spacer(Modifier.width(8.dp))
                                Sym("pin.fill", 12.dp, Theme.accent)
                            }
                        }
                        // Window rows
                        q.windows.forEachIndexed { idx, w ->
                            val isLast = idx == q.windows.lastIndex && q.asOf.isEmpty()
                            val winPinned = QuotaGlance.windowPinId(q.id, w) in pinSet
                            val name = QuotaGlance.windowDisplayName(w)
                            IosRow(separator = !isLast, separatorInset = 44.dp) {
                                if (w.text.isNotEmpty() || w.unlimited) {
                                    T(
                                        name,
                                        IosFont.subheadline,
                                        Theme.Text.secondary,
                                        Modifier.weight(1f),
                                        maxLines = 1,
                                        overflow = TextOverflow.Ellipsis,
                                    )
                                    Spacer(Modifier.width(8.dp))
                                    T(QuotaGlance.windowLeftLabel(w), IosFont.subheadline, Theme.Text.primary, maxLines = 1)
                                    if (winPinned) {
                                        Spacer(Modifier.width(6.dp))
                                        Sym("pin.fill", 11.dp, Theme.accent)
                                    }
                                } else {
                                    val left = (100.0 - w.used).coerceIn(0.0, 100.0)
                                    val barColor = when {
                                        left <= QuotaGlance.LOW_THRESHOLD -> Sys.red
                                        left <= 30.0 -> Sys.orange
                                        else -> Theme.Text.primary.copy(alpha = 0.55f)
                                    }
                                    Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(5.dp)) {
                                        Row(verticalAlignment = Alignment.CenterVertically) {
                                            T(
                                                name,
                                                IosFont.subheadline,
                                                Theme.Text.secondary,
                                                Modifier.weight(1f),
                                                maxLines = 1,
                                                overflow = TextOverflow.Ellipsis,
                                            )
                                            Spacer(Modifier.width(8.dp))
                                            T(
                                                QuotaGlance.pctText(left),
                                                IosFont.subheadline.copy(fontWeight = FontWeight.Medium, fontFeatureSettings = "tnum"),
                                                if (left <= QuotaGlance.LOW_THRESHOLD) Sys.red else Theme.Text.primary,
                                                maxLines = 1,
                                            )
                                            if (w.resetsAt.isNotEmpty()) {
                                                val reset = QuotaGlance.formatResetTime(w.resetsAt)
                                                if (reset.isNotEmpty()) {
                                                    Spacer(Modifier.width(8.dp))
                                                    T(reset, IosFont.footnote, Theme.Text.tertiary, maxLines = 1)
                                                }
                                            }
                                            if (winPinned) {
                                                Spacer(Modifier.width(6.dp))
                                                Sym("pin.fill", 11.dp, Theme.accent)
                                            }
                                        }
                                        Box(
                                            Modifier
                                                .fillMaxWidth()
                                                .height(4.dp)
                                                .clip(RoundedCornerShape(999.dp))
                                                .background(Theme.Text.primary.copy(alpha = 0.08f)),
                                        ) {
                                            Box(
                                                Modifier
                                                    .fillMaxWidth((left / 100.0).toFloat().coerceIn(0f, 1f))
                                                    .fillMaxHeight()
                                                    .clip(RoundedCornerShape(999.dp))
                                                    .background(barColor),
                                            )
                                        }
                                    }
                                }
                            }
                        }
                        if (q.asOf.isNotEmpty()) {
                            IosRow(separator = false, separatorInset = 44.dp) {
                                T(
                                    "As of ${QuotaGlance.formatResetTime(q.asOf)}",
                                    IosFont.footnote,
                                    Theme.Text.tertiary,
                                )
                            }
                        }
                    }
                }
            }
        }
    }
}
