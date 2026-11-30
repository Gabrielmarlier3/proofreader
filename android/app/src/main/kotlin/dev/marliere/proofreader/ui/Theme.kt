package dev.marliere.proofreader.ui

import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.ui.graphics.Color

// The colors of the extension's design, in light and dark.
data class Palette(
    val page: Color,
    val surface: Color,
    val text: Color,
    val muted: Color,
    val line: Color,
    val soft: Color,
    val selected: Color,
    val accent: Color,
    val link: Color,
    val applyBg: Color,
    val applyFg: Color,
    val del: Color,
    val ins: Color,
    val spelling: Color,
    val grammar: Color,
    val punctuation: Color,
    val okBg: Color,
    val ok: Color,
    val warnBg: Color,
    val warn: Color,
    val kbd: Color,
    val logo: Color = Color(0xFF0D74CE),
)

val Light = Palette(
    page = Color(0xFFF5F6F8), surface = Color(0xFFFFFFFF), text = Color(0xFF1B1F24), muted = Color(0xFF5F6670),
    line = Color(0xFFE3E5E9), soft = Color(0xFFEEF0F3), selected = Color(0xFFEEF4FD), accent = Color(0xFF0B63C4),
    link = Color(0xFF0A58AD), applyBg = Color(0xFFE7F0FB), applyFg = Color(0xFF0A58AD), del = Color(0xFFB3261E),
    ins = Color(0xFF13703F), spelling = Color(0xFFD4373D), grammar = Color(0xFFC47A06), punctuation = Color(0xFF0E8276),
    okBg = Color(0xFFE6F4EC), ok = Color(0xFF13703F), warnBg = Color(0xFFFDF0E1), warn = Color(0xFFA55A00), kbd = Color(0xFFF4F5F7),
)

val Dark = Palette(
    page = Color(0xFF111214), surface = Color(0xFF1A1C1F), text = Color(0xFFECEEF1), muted = Color(0xFFA3A9B2),
    line = Color(0xFF30343A), soft = Color(0xFF25282D), selected = Color(0xFF1C2A3D), accent = Color(0xFF1F6FCC),
    link = Color(0xFF8CC4FF), applyBg = Color(0xFF1D2B3D), applyFg = Color(0xFF8CC4FF), del = Color(0xFFFF8F86),
    ins = Color(0xFF6FD69A), spelling = Color(0xFFFF6B6B), grammar = Color(0xFFF2B240), punctuation = Color(0xFF3CC4B4),
    okBg = Color(0xFF173326), ok = Color(0xFF6FD69A), warnBg = Color(0xFF3A2A14), warn = Color(0xFFF2B240), kbd = Color(0xFF25282D),
)

val LocalPalette = staticCompositionLocalOf { Light }

@Composable
fun ProofreaderTheme(content: @Composable () -> Unit) {
    val palette = if (isSystemInDarkTheme()) Dark else Light
    val scheme = (if (isSystemInDarkTheme()) darkColorScheme() else lightColorScheme()).copy(
        primary = palette.accent,
        onPrimary = Color.White,
        background = palette.page,
        onBackground = palette.text,
        surface = palette.surface,
        onSurface = palette.text,
        onSurfaceVariant = palette.muted,
        outline = palette.line,
        error = palette.warn,
    )
    CompositionLocalProvider(LocalPalette provides palette) {
        MaterialTheme(colorScheme = scheme, content = content)
    }
}
