package me.yetone.alma.artifacts

import android.content.ClipData
import android.content.ClipDescription
import android.content.ClipboardManager
import android.content.Context
import me.yetone.alma.support.Platform

/** The system clipboard (UIPasteboard.general). */
internal object Pasteboard {
    private val cm: ClipboardManager? get() = Platform.context.getSystemService(Context.CLIPBOARD_SERVICE) as? ClipboardManager

    /** Whether there is text to paste, from the clip's description only
     *  (no read of the contents). */
    val hasStrings: Boolean
        get() = try {
            val d = cm?.primaryClipDescription
            d != null && (d.hasMimeType(ClipDescription.MIMETYPE_TEXT_PLAIN) || d.hasMimeType(ClipDescription.MIMETYPE_TEXT_HTML))
        } catch (_: Throwable) { false }

    var string: String?
        get() = try { cm?.primaryClip?.takeIf { it.itemCount > 0 }?.getItemAt(0)?.coerceToText(Platform.context)?.toString() } catch (_: Throwable) { null }
        set(value) {
            try { cm?.setPrimaryClip(ClipData.newPlainText("Suzuka", value ?: "")) } catch (_: Throwable) {}
        }

    fun addListener(l: ClipboardManager.OnPrimaryClipChangedListener) { cm?.addPrimaryClipChangedListener(l) }
    fun removeListener(l: ClipboardManager.OnPrimaryClipChangedListener) { cm?.removePrimaryClipChangedListener(l) }
}
