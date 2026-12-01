package dev.marliere.proofreader.bubble

import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.FastOutSlowInEasing
import androidx.compose.animation.core.StartOffset
import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.keyframes
import androidx.compose.animation.core.rememberInfiniteTransition
import androidx.compose.animation.core.tween
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.defaultMinSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.remember
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.IntOffset
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import dev.marliere.proofreader.R
import dev.marliere.proofreader.check.CheckResult
import dev.marliere.proofreader.check.Issue
import dev.marliere.proofreader.check.Progress
import dev.marliere.proofreader.check.around
import dev.marliere.proofreader.errorText
import dev.marliere.proofreader.fixPreview
import dev.marliere.proofreader.kindColor
import dev.marliere.proofreader.kindLabel
import dev.marliere.proofreader.ui.Dot
import dev.marliere.proofreader.ui.Glyph
import dev.marliere.proofreader.ui.GlyphButton
import dev.marliere.proofreader.ui.GlyphIcon
import dev.marliere.proofreader.ui.LocalPalette
import dev.marliere.proofreader.ui.Palette
import dev.marliere.proofreader.ui.PrimaryButton
import dev.marliere.proofreader.ui.SecondaryButton
import kotlinx.coroutines.delay

private val countColor = Color(0xFFE5484D)
private val checkingColor = Color(0xFF8B8D98)
private val problemColor = Color(0xFF60646C)
private val cleanColor = Color(0xFF30A46C)
private const val WAVE_MS = 900
private const val CLEAN_STAYS_MS = 1_200L
private const val CLEAN_FADES_MS = 300
private const val WAVE_STEP_MS = 150

sealed interface Badge {
    data object Hidden : Badge
    data object Checking : Badge
    data class Count(val count: Int, val pending: Boolean = false) : Badge
    data class Failed(val error: String, val resetsAt: String?) : Badge
    data object Unconfigured : Badge
    data object Clean : Badge
}

// The bubble's state after a change: the count while errors are known, dots while asking, a check right after a check
// of the whole text finds nothing, or nothing at all.
fun nextBadge(previous: Badge, issues: Int, progress: Progress, asked: Boolean, failure: CheckResult.Failed?): Badge {
    val checking = asked && progress.waiting
    return when {
        issues > 0 -> Badge.Count(issues, pending = checking)
        checking -> Badge.Checking
        asked && !progress.complete && failure != null -> Badge.Failed(failure.error, failure.resetsAt)
        asked && progress.complete && (previous == Badge.Checking || previous is Badge.Count || previous == Badge.Clean) -> Badge.Clean
        else -> Badge.Hidden
    }
}

interface BubbleActions {
    fun open()
    fun apply()
    fun ignore()
    fun previous()
    fun next()
    fun fixAll()
    fun close()
    fun retry()
    fun openSettings()
}

// What the bubble and its panel show, changed by the service on the main thread.
class BubbleModel {
    var badge by mutableStateOf<Badge>(Badge.Hidden)
    var text by mutableStateOf("")
    var issues by mutableStateOf<List<Issue>>(emptyList())
    var index by mutableIntStateOf(0)
    var refused by mutableStateOf(false)
    var maxHeight by mutableIntStateOf(0)
    var progress by mutableStateOf<Progress?>(null)
}

// The pill next to the field: the number of errors, dots while checking, or an exclamation mark when it cannot check.
@Composable
fun BubbleChip(model: BubbleModel, actions: BubbleActions) {
    val badge = model.badge
    val (label, color) = when (badge) {
        is Badge.Count -> badge.count.toString() to countColor
        Badge.Checking -> "···" to checkingColor
        Badge.Clean -> "" to cleanColor
        else -> "!" to problemColor
    }
    val description = when (badge) {
        is Badge.Count -> pluralStringResource(R.plurals.bubble_count, badge.count, badge.count)
        Badge.Checking -> stringResource(R.string.bubble_checking)
        Badge.Clean -> stringResource(R.string.bubble_clean)
        else -> stringResource(R.string.bubble_failed)
    }
    val fading = remember { Animatable(1f) }
    LaunchedEffect(badge) {
        fading.snapTo(1f)
        if (badge == Badge.Clean) {
            delay(CLEAN_STAYS_MS)
            fading.animateTo(0f, tween(CLEAN_FADES_MS))
        }
    }
    Box(
        Modifier
            .size(BUBBLE_DP.dp)
            .graphicsLayer { alpha = fading.value }
            .clickable(interactionSource = null, indication = null, role = Role.Button) { actions.open() }
            .semantics { contentDescription = description },
        contentAlignment = Alignment.Center,
    ) {
        Box(
            Modifier
                .defaultMinSize(minWidth = 26.dp)
                .height(26.dp)
                .shadow(3.dp, RoundedCornerShape(13.dp))
                .clip(RoundedCornerShape(13.dp))
                .background(color)
                .padding(horizontal = 7.dp),
            contentAlignment = Alignment.Center,
        ) {
            when {
                badge == Badge.Checking -> Wave()
                badge == Badge.Clean -> GlyphIcon(Glyph.CHECK, Color.White, 16.dp, stroke = 3f)
                badge is Badge.Count && badge.pending -> Row(verticalAlignment = Alignment.CenterVertically) {
                    Text(label, color = Color.White, fontSize = 13.sp, fontWeight = FontWeight.SemiBold)
                    Spacer(Modifier.width(4.dp))
                    Wave(dot = 3.dp, gap = 2.dp)
                }
                else -> Text(label, color = Color.White, fontSize = 13.sp, fontWeight = FontWeight.SemiBold)
            }
        }
    }
}

// Three dots that rise one after the other, while the server has not answered yet.
@Composable
private fun Wave(dot: Dp = 4.dp, gap: Dp = 3.dp) {
    val wave = rememberInfiniteTransition(label = "wave")
    Row(horizontalArrangement = Arrangement.spacedBy(gap), verticalAlignment = Alignment.CenterVertically) {
        repeat(3) { i ->
            val lift by wave.animateFloat(
                initialValue = 0f,
                targetValue = 0f,
                animationSpec = infiniteRepeatable(
                    animation = keyframes {
                        durationMillis = WAVE_MS
                        0f at 0
                        -3f at WAVE_MS / 4 using FastOutSlowInEasing
                        0f at WAVE_MS / 2 using FastOutSlowInEasing
                    },
                    initialStartOffset = StartOffset(i * WAVE_STEP_MS),
                ),
                label = "dot$i",
            )
            Box(
                Modifier
                    .offset { IntOffset(0, lift.dp.roundToPx()) }
                    .size(dot)
                    .clip(RoundedCornerShape(50))
                    .background(Color.White),
            )
        }
    }
}

// The card that goes through the errors one at a time, or says why the bubble cannot check.
@Composable
fun PanelCard(model: BubbleModel, actions: BubbleActions) {
    val palette = LocalPalette.current
    val shape = RoundedCornerShape(16.dp)
    val most = with(LocalDensity.current) { model.maxHeight.toDp() }
    Column(
        Modifier
            .fillMaxWidth()
            .padding(horizontal = 10.dp, vertical = 4.dp)
            .heightIn(max = most)
            .shadow(8.dp, shape)
            .clip(shape)
            .background(palette.surface)
            .border(1.dp, palette.line, shape)
            .verticalScroll(rememberScrollState())
            .padding(14.dp),
        verticalArrangement = Arrangement.spacedBy(10.dp),
    ) {
        when (val badge = model.badge) {
            Badge.Unconfigured -> Problem(palette, stringResource(R.string.fix_setup_title), stringResource(R.string.fix_setup_text), actions) {
                PrimaryButton(stringResource(R.string.fix_open_settings), { actions.openSettings() }, Modifier.fillMaxWidth())
            }
            is Badge.Failed -> Problem(palette, stringResource(R.string.fix_failed_title), errorText(LocalContext.current, badge.error, badge.resetsAt), actions) {
                SecondaryButton(stringResource(R.string.fix_retry), { actions.retry() }, Modifier.fillMaxWidth())
            }
            else -> model.issues.getOrNull(model.index)?.let { Walk(palette, model, it, actions) }
        }
    }
}

@Composable
private fun Walk(palette: Palette, model: BubbleModel, issue: Issue, actions: BubbleActions) {
    val total = model.issues.size
    Row(verticalAlignment = Alignment.CenterVertically) {
        Dot(kindColor(palette, issue.kind))
        Spacer(Modifier.width(8.dp))
        Text(
            stringResource(R.string.walk_position, stringResource(kindLabel(issue.kind)), model.index + 1, total),
            color = palette.muted, fontSize = 12.sp, fontWeight = FontWeight.SemiBold, modifier = Modifier.weight(1f),
        )
        if (total > 1) {
            GlyphButton(Glyph.BACK, stringResource(R.string.walk_previous), filled = false) { actions.previous() }
            Spacer(Modifier.width(6.dp))
            GlyphButton(Glyph.FORWARD, stringResource(R.string.walk_next), filled = false) { actions.next() }
            Spacer(Modifier.width(6.dp))
        }
        GlyphButton(Glyph.CLOSE, stringResource(R.string.fix_close), filled = false) { actions.close() }
    }
    Text(
        fixPreview(palette, around(model.text, issue.start, issue.end), issue, stringResource(R.string.fix_remove)),
        color = palette.text, fontSize = 15.sp, lineHeight = 21.sp,
    )
    if (issue.reason.isNotBlank()) {
        Text(issue.reason, color = palette.muted, fontSize = 13.sp, lineHeight = 18.sp, maxLines = 3, overflow = TextOverflow.Ellipsis)
    }
    model.progress?.takeIf { !it.complete && it.waiting }?.let { progress ->
        Text(pluralStringResource(R.plurals.walk_checking_rest, progress.total, progress.done, progress.total), color = palette.muted, fontSize = 12.sp)
    }
    if (model.refused) Text(stringResource(R.string.walk_refused), color = palette.warn, fontSize = 13.sp, lineHeight = 18.sp)
    Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
        PrimaryButton(stringResource(R.string.walk_apply), { actions.apply() }, Modifier.weight(1f), Glyph.CHECK)
        SecondaryButton(stringResource(R.string.walk_ignore), { actions.ignore() })
    }
    if (total > 1) SecondaryButton(stringResource(R.string.walk_fix_all, total), { actions.fixAll() }, Modifier.fillMaxWidth())
}

@Composable
private fun Problem(palette: Palette, title: String, text: String, actions: BubbleActions, action: @Composable () -> Unit) {
    Row(verticalAlignment = Alignment.CenterVertically) {
        Text(title, color = palette.text, fontSize = 16.sp, fontWeight = FontWeight.SemiBold, modifier = Modifier.weight(1f))
        GlyphButton(Glyph.CLOSE, stringResource(R.string.fix_close), filled = false) { actions.close() }
    }
    Text(text, color = palette.muted, fontSize = 14.sp, lineHeight = 20.sp)
    action()
}

const val BUBBLE_DP = 44
