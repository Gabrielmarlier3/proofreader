package dev.marliere.proofreader.bubble

import android.accessibilityservice.AccessibilityService
import android.content.Intent
import android.content.res.Configuration
import android.graphics.Point
import android.graphics.Rect
import android.graphics.RectF
import android.os.Bundle
import android.os.Handler
import android.os.Looper
import android.os.SystemClock
import android.view.WindowManager
import android.view.accessibility.AccessibilityEvent
import android.view.accessibility.AccessibilityNodeInfo
import android.view.accessibility.AccessibilityWindowInfo
import androidx.compose.ui.graphics.toArgb
import dev.marliere.proofreader.BuildConfig
import dev.marliere.proofreader.Proofreader
import dev.marliere.proofreader.SettingsActivity
import dev.marliere.proofreader.Setup
import dev.marliere.proofreader.check.Checker
import dev.marliere.proofreader.check.Issue
import dev.marliere.proofreader.check.Shared
import dev.marliere.proofreader.check.apart
import dev.marliere.proofreader.check.applyIssues
import dev.marliere.proofreader.check.applyOne
import dev.marliere.proofreader.check.keepOpen
import dev.marliere.proofreader.check.splitSentences
import dev.marliere.proofreader.kindColor
import dev.marliere.proofreader.ui.Dark
import dev.marliere.proofreader.ui.Light
import java.util.concurrent.Executors

private const val SETTLE = 120L
private const val SENTENCE_PAUSE = 250L
private const val TYPING_PAUSE = 1_200L
private const val ECHO = 1_000L
private const val REDRAW_AFTER = 250L
private const val REDRAWS = 4
private const val CLEAN_SHOWN = 1_500L

// Whether the bubble underlines fields, and the text of a field it cannot draw in, for the system spell checker to know where to step aside.
object Underlined {
    @Volatile
    var running = false

    @Volatile
    var blind: String? = null
}

// The bubble: watches the field being typed in, in any app, and walks through the errors the server finds in it as they arrive.
class FieldService : AccessibilityService(), BubbleActions {
    private val main = Handler(Looper.getMainLooper())
    private val worker = Executors.newSingleThreadExecutor()
    private val model = BubbleModel()
    private lateinit var shared: Shared
    private lateinit var checker: Checker
    private var overlay: Overlay? = null
    private var field: AccessibilityNodeInfo? = null
    private var text = ""
    private var asked: String? = null
    private var panelOpen = false
    private var replaced: String? = null
    private var writtenAt = 0L
    private val ignored = mutableSetOf<String>()
    private var scrolls = 0
    private var drawn: String? = null
    private var redraws = 0

    private val refresh = Runnable { refresh() }
    private val check = Runnable { check() }
    private val redraw = Runnable { place() }
    private val fade = Runnable {
        if (model.badge == Badge.Clean) {
            model.badge = Badge.Hidden
            place()
        }
    }
    private val landed = Runnable {
        show()
        place()
    }
    private val arrived: () -> Unit = {
        main.removeCallbacks(landed)
        main.post(landed)
    }

    override fun onServiceConnected() {
        shared = Proofreader.shared(this)
        checker = Checker(shared)
        overlay = Overlay(this, model, this)
        shared.onChecked(arrived)
        Underlined.running = true
    }

    override fun onAccessibilityEvent(event: AccessibilityEvent) {
        if (event.eventType == AccessibilityEvent.TYPE_VIEW_SCROLLED) scrolls++
        main.removeCallbacks(refresh)
        main.postDelayed(refresh, SETTLE)
    }

    override fun onInterrupt() {}

    override fun onDestroy() {
        Underlined.running = false
        Underlined.blind = null
        if (::shared.isInitialized) shared.offChecked(arrived)
        main.removeCallbacksAndMessages(null)
        overlay?.destroy()
        worker.shutdownNow()
        super.onDestroy()
    }

    private fun refresh() {
        if (overlay == null) return
        val node = findFocus(AccessibilityNodeInfo.FOCUS_INPUT)
        val facts = node?.let { FieldFacts(it.packageName?.toString().orEmpty(), it.isEditable, it.isPassword, it.isShowingHintText, it.text?.toString().orEmpty(), it.inputType) }
        val own = if (BuildConfig.DEBUG) "" else packageName
        if (node == null || facts == null || !watches(facts, own)) return forget()
        if (node != field) forget()
        field = node
        val echo = SystemClock.uptimeMillis() - writtenAt < ECHO && facts.text == replaced
        if (facts.text != text && !echo) {
            text = facts.text
            changed()
        }
        Underlined.blind = if (locates(node)) null else text
        place()
    }

    // A change typed by the person: what is known shows at once, and the check goes after a sentence ends or the typing pauses.
    private fun changed() {
        main.removeCallbacks(check)
        main.removeCallbacks(fade)
        closePanel(collapse = false)
        show()
        main.postDelayed(check, pauseFor(text, field?.textSelectionEnd?.takeIf { it >= 0 }, SENTENCE_PAUSE, TYPING_PAUSE))
    }

    // Asks the server for the sentences not known yet, nearest to the cursor first, without waiting for any answer.
    private fun check() {
        main.removeCallbacks(check)
        if (!Setup(this).ready) {
            model.badge = Badge.Unconfigured
            place()
            return
        }
        asked = text
        val now = text
        val caret = field?.textSelectionEnd?.takeIf { it >= 0 }
        worker.execute {
            checker.issues(now, 0, everything = true, caret = caret)
            main.post(landed)
        }
        show()
        place()
    }

    // Shows what is known of the field's text: the errors found so far, with a wave while the rest is on its way.
    private fun show() {
        if (field == null || !::checker.isInitialized) return
        val (found, progress) = checker.cached(text)
        val open = model.issues.getOrNull(model.index)
        model.text = text
        model.issues = apart(found).filter { key(it) !in ignored }
        model.index = keepOpen(model.issues, open)
        model.progress = progress
        if (model.badge == Badge.Unconfigured && !Setup(this).ready) return
        val previous = model.badge
        model.badge = nextBadge(previous, model.issues.size, progress, asked == text, shared.lastFailure)
        if (model.badge == Badge.Clean && previous != Badge.Clean) {
            main.removeCallbacks(fade)
            main.postDelayed(fade, CLEAN_SHOWN)
        }
        if (panelOpen && (model.badge == Badge.Hidden || model.badge == Badge.Clean)) closePanel(collapse = false)
    }

    private fun forget() {
        main.removeCallbacks(check)
        main.removeCallbacks(fade)
        field = null
        text = ""
        asked = null
        panelOpen = false
        ignored.clear()
        model.badge = Badge.Hidden
        model.issues = emptyList()
        model.progress = null
        drawn = null
        Underlined.blind = null
        overlay?.hidePanel()
        overlay?.hideBubble()
        overlay?.showLines(emptyList())
    }

    private fun place() {
        val overlay = overlay ?: return
        val node = field ?: return
        val bounds = Rect().also(node::getBoundsInScreen)
        val box = Box(bounds.left, bounds.top, bounds.right, bounds.bottom)
        val screen = screenSize()
        val floor = keyboardTop() ?: screen.y
        drawLines(overlay, node, box, floor)
        if (panelOpen) {
            overlay.hideBubble()
            val spot = panelSpot(box, top = dp(32), floor = floor, screenHeight = screen.y, gap = dp(8), least = dp(280))
            model.maxHeight = spot.maxHeight
            overlay.showPanel(spot)
        } else {
            overlay.hidePanel()
            if (model.badge == Badge.Hidden) overlay.hideBubble() else overlay.showBubble(bubbleSpot(box, dp(BUBBLE_DP), screen.x, floor))
        }
    }

    // Underlines the errors where the field says its characters are, again only when the text, the errors or the field's place changed.
    private fun drawLines(overlay: Overlay, node: AccessibilityNodeInfo, box: Box, floor: Int) {
        val open = if (panelOpen) model.issues.getOrNull(model.index) else null
        val key = "$text|${model.issues.hashCode()}|$box|$floor|$scrolls|$open|${model.text == text}"
        if (key == drawn) return
        if (key != drawn?.substringBefore('#')) redraws = 0
        drawn = key
        if (model.text != text || !locates(node)) return overlay.showLines(emptyList())
        val night = resources.configuration.uiMode and Configuration.UI_MODE_NIGHT_MASK == Configuration.UI_MODE_NIGHT_YES
        val palette = if (night) Dark else Light
        var missing = false
        overlay.showLines(model.issues.flatMap { issue ->
            val boxes = boxesOf(node, issue, box)
            if (boxes.isEmpty()) missing = true
            boxes.mapNotNull { clip(it, box, floor) }.map { Mark(it, kindColor(palette, issue.kind).toArgb(), issue == open) }
        })
        if (missing && redraws < REDRAWS) {
            redraws++
            drawn = "$key#$redraws"
            main.removeCallbacks(redraw)
            main.postDelayed(redraw, REDRAW_AFTER)
        }
    }

    private fun locates(node: AccessibilityNodeInfo): Boolean =
        node.availableExtraData?.contains(AccessibilityNodeInfo.EXTRA_DATA_TEXT_CHARACTER_LOCATION_KEY) == true

    @Suppress("DEPRECATION")
    private fun boxesOf(node: AccessibilityNodeInfo, issue: Issue, field: Box): List<Stroke> {
        val arguments = Bundle().apply {
            putInt(AccessibilityNodeInfo.EXTRA_DATA_TEXT_CHARACTER_LOCATION_ARG_START_INDEX, issue.start)
            putInt(AccessibilityNodeInfo.EXTRA_DATA_TEXT_CHARACTER_LOCATION_ARG_LENGTH, issue.end - issue.start)
        }
        if (!node.refreshWithExtraData(AccessibilityNodeInfo.EXTRA_DATA_TEXT_CHARACTER_LOCATION_KEY, arguments)) return emptyList()
        val found = node.extras.getParcelableArray(AccessibilityNodeInfo.EXTRA_DATA_TEXT_CHARACTER_LOCATION_KEY) ?: return emptyList()
        return strokes(found.map { (it as? RectF)?.let { r -> Stroke(r.left, r.top, r.right, r.bottom) } }, field)
    }

    @Suppress("DEPRECATION")
    private fun screenSize(): Point = Point().also { getSystemService(WindowManager::class.java).defaultDisplay.getRealSize(it) }

    private fun keyboardTop(): Int? =
        windows.firstOrNull { it.type == AccessibilityWindowInfo.TYPE_INPUT_METHOD }?.let { Rect().also(it::getBoundsInScreen).top }

    private fun dp(value: Int): Int = (value * resources.displayMetrics.density).toInt()

    private fun key(issue: Issue): String = "${issue.original}\u0000${issue.suggestion}"

    // Reads the field again and says whether it still holds the text the errors were found in, checking anew when it does not.
    private fun unchanged(): Boolean {
        val node = field ?: return false
        if (!node.refresh()) {
            forget()
            return false
        }
        val now = node.text?.toString().orEmpty()
        if (now == text && model.text == text) return true
        text = now
        changed()
        place()
        return false
    }

    private fun write(value: String): Boolean {
        val node = field ?: return false
        val arguments = Bundle().apply { putCharSequence(AccessibilityNodeInfo.ACTION_ARGUMENT_SET_TEXT_CHARSEQUENCE, value) }
        replaced = text
        if (!node.performAction(AccessibilityNodeInfo.ACTION_SET_TEXT, arguments)) return false
        writtenAt = SystemClock.uptimeMillis()
        text = value
        asked = value
        model.refused = false
        return true
    }

    private fun select(start: Int, end: Int) {
        val arguments = Bundle().apply {
            putInt(AccessibilityNodeInfo.ACTION_ARGUMENT_SELECTION_START_INT, start)
            putInt(AccessibilityNodeInfo.ACTION_ARGUMENT_SELECTION_END_INT, end)
        }
        field?.performAction(AccessibilityNodeInfo.ACTION_SET_SELECTION, arguments)
    }

    private fun selectCurrent() {
        model.issues.getOrNull(model.index)?.let { select(it.start, it.end) }
    }

    // After an error is fixed or ignored: the next one is selected, or the panel closes with the cursor after the last change.
    private fun moveOn(cursor: Int) {
        show()
        if (model.issues.isEmpty()) {
            select(cursor, cursor)
            closePanel(collapse = false)
        } else {
            selectCurrent()
        }
        place()
    }

    private fun closePanel(collapse: Boolean) {
        if (!panelOpen) return
        panelOpen = false
        model.refused = false
        overlay?.hidePanel()
        if (collapse && model.text == text) model.issues.getOrNull(model.index)?.let { select(it.end, it.end) }
    }

    override fun open() {
        when (model.badge) {
            is Badge.Count -> {
                show()
                if (model.issues.isEmpty()) return place()
                model.index = 0
                model.refused = false
                panelOpen = true
                place()
                selectCurrent()
            }
            is Badge.Failed, Badge.Unconfigured -> {
                panelOpen = true
                place()
            }
            else -> {}
        }
    }

    override fun apply() {
        val issue = model.issues.getOrNull(model.index) ?: return
        if (!unchanged()) return
        val before = text
        val applied = applyOne(before, issue, model.issues) ?: return changed()
        if (!write(applied.text)) {
            model.refused = true
            return
        }
        checker.learn(before, listOf(issue))
        moveOn(issue.start + issue.suggestion.length)
    }

    override fun ignore() {
        val issue = model.issues.getOrNull(model.index) ?: return
        ignored += key(issue)
        splitSentences(text).firstOrNull { issue.start >= it.start && issue.end <= it.start + it.text.length }?.let {
            Proofreader.forget(this, it.text, issue.original)
        }
        moveOn(issue.end)
    }

    override fun previous() {
        if (model.issues.isEmpty()) return
        model.index = (model.index - 1 + model.issues.size) % model.issues.size
        selectCurrent()
    }

    override fun next() {
        if (model.issues.isEmpty()) return
        model.index = (model.index + 1) % model.issues.size
        selectCurrent()
    }

    override fun fixAll() {
        if (!unchanged()) return
        val before = text
        val all = apart(model.issues)
        val fixed = applyIssues(before, all)
        if (!write(fixed)) {
            model.refused = true
            return
        }
        checker.learn(before, all)
        moveOn(fixed.length)
    }

    override fun close() {
        closePanel(collapse = true)
        place()
    }

    override fun retry() {
        shared.retryNow()
        closePanel(collapse = false)
        check()
    }

    override fun openSettings() {
        closePanel(collapse = false)
        place()
        startActivity(Intent(this, SettingsActivity::class.java).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK))
    }
}
