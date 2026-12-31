// Shared frosted-glass surface modifier used by the composer, hold-to-talk
// pill, and Herdr agent composer cards.

package me.yetone.alma.design

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.runtime.remember
import androidx.compose.ui.Modifier
import androidx.compose.ui.composed
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.Shape
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import dev.chrisbanes.haze.HazeStyle
import dev.chrisbanes.haze.HazeTint
import dev.chrisbanes.haze.hazeEffect

enum class GlassWeight {
    /** Cards, controls, the composer. */
    Regular,
    /** Lighter translucent surface. */
    Light,
}

/** A shadow of [color] around [shape], drawn only outside it (so it never greys translucent glass). */
fun Modifier.tintedShadow(shape: Shape, color: Color, radius: Dp, dy: Dp): Modifier =
    cachedOuterShadow(shape, color, radius, dy)

/**
 * Frosted glass in [shape]: blurs the page behind it when [blur] is enabled and a glass
 * source is provided (`LocalHaze`), then the light or regular tint, a 0.5dp edge of
 * light and, unless [shadow] is off, a near and a soft far shadow.
 */
fun Modifier.personalGlass(
    shape: Shape,
    weight: GlassWeight = GlassWeight.Regular,
    shadow: Boolean = true,
    blur: Boolean = true,
): Modifier = composed {
    val haze = if (blur) LocalHaze.current else null
    val tint = if (weight == GlassWeight.Regular) Theme.Personal.glass else Theme.Personal.glassLight
    val page = Theme.Personal.page
    val shadowed = if (!shadow) this else this
        .tintedShadow(shape, Theme.Personal.shadow, if (weight == GlassWeight.Regular) 15.dp else 10.dp, if (weight == GlassWeight.Regular) 10.dp else 6.dp)
        .tintedShadow(shape, Theme.Personal.shadowNear, 1.dp, 1.dp)
    val clipped = shadowed.clip(shape)
    // Visual effects off or flat-background surfaces (blur=false): the material over the page.
    val filled = if (blur && haze != null && haze.hasSource && !plainEffects) {
        val style = remember(page, tint) {
            HazeStyle(backgroundColor = page, tints = listOf(HazeTint(tint)), blurRadius = 24.dp, noiseFactor = 0f)
        }
        clipped.hazeEffect(haze, style) { inputScale = WideBlurInput }
    } else if (blur && haze != null) {
        // Rows scroll under it but stay out of the blur (a chat holding a
        // widget): Haze would draw nothing, so the composer was clear and
        // the reply read through what was typed. The material over the
        // page itself, which hides them.
        clipped.background(page).background(tint)
    } else {
        // Nothing to blur: the material over the solid page.
        clipped.background(page.copy(alpha = 0.35f)).background(tint)
    }
    filled.border(0.5.dp, Theme.Personal.glassEdge, shape)
}
