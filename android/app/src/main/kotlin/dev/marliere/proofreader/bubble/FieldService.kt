package dev.marliere.proofreader.bubble

import android.accessibilityservice.AccessibilityService
import android.content.Intent
import android.graphics.Point
import android.graphics.Rect
import android.os.Bundle
import android.os.Handler
import android.os.Looper
import android.os.SystemClock
import android.view.WindowManager
import android.view.accessibility.AccessibilityEvent
import android.view.accessibility.AccessibilityNodeInfo
import android.view.accessibility.AccessibilityWindowInfo
import dev.marliere.proofreader.Proofreader
import dev.marliere.proofreader.SettingsActivity
import dev.marliere.proofreader.Setup
import dev.marliere.proofreader.check.CheckResult
import dev.marliere.proofreader.check.Checker
import dev.marliere.proofreader.check.Issue
import dev.marliere.proofreader.check.apart
import dev.marliere.proofreader.check.applyIssues
import dev.marliere.proofreader.check.applyOne
import dev.marliere.proofreader.check.around
import java.util.concurrent.Executors

private const val SETTLE = 120L
private const val TYPING_PAUSE = 1_200L
private const val SHOW_CHECKING_AFTER = 600L
private const val WAIT_FOR_SERVER = 15_000L
private const val ECHO = 1_000L

// The bubble: watches the field being typed in, in any app, and walks through the errors the server finds in it.
class FieldService : AccessibilityService(), BubbleActions {
    private val main = Handler(Looper.getMainLooper())
    private val worker = Executors.newSingleThreadExecutor()
    private val model = BubbleModel()
    private lateinit var checker: Checker
    private var overlay: Overlay? = null
    private var field: AccessibilityNodeInfo? = null
    private var text = ""
    private var checked: String? = null
    private var generation = 0
    private var panelOpen = false
    private var replaced: String? = null
    private var writtenAt = 0L
    private val ignored = mutableSetOf<String>()

    private val refresh = Runnable { refresh() }
    private val check = Runnable { check() }
    private val showChecking = Runnable {
        if (checked != text) {
            model.badge = Badge.Checking
            place()
        }
    }

    override fun onServiceConnected() {
        checker = Checker(Proofreader.shared(this))
        overlay = Overlay(this, model, this)
    }

    override fun onAccessibilityEvent(event: AccessibilityEvent) {
        main.removeCallbacks(refresh)
        main.postDelayed(refresh, SETTLE)
    }

    override fun onInterrupt() {}

    override fun onDestroy() {
        main.removeCallbacksAndMessages(null)
        overlay?.destroy()
        worker.shutdownNow()
        super.onDestroy()
    }

    private fun refresh() {
        if (overlay == null) return
        val node = findFocus(AccessibilityNodeInfo.FOCUS_INPUT)
        val facts = node?.let { FieldFacts(it.packageName?.toString().orEmpty(), it.isEditable, it.isPassword, it.isShowingHintText, it.text?.toString().orEmpty(), it.inputType) }
        if (node == null || facts == null || !watches(facts, packageName)) return forget()
        if (node != field) forget()
        field = node
        val echo = SystemClock.uptimeMillis() - writtenAt < ECHO && facts.text == replaced
        if (facts.text != text && !echo) {
            text = facts.text
            changed()
        }
        place()
    }

    private fun changed() {
        generation++
        main.removeCallbacks(check)
        main.removeCallbacks(showChecking)
        closePanel(collapse = false)
        main.postDelayed(check, TYPING_PAUSE)
    }

    private fun check() {
        main.removeCallbacks(check)
        if (!Setup(this).ready) {
            model.badge = Badge.Unconfigured
            place()
            return
        }
        val asked = text
        val round = generation
        main.postDelayed(showChecking, SHOW_CHECKING_AFTER)
        worker.execute {
            val found = checker.issues(asked, WAIT_FOR_SERVER, everything = true)
            val failure = Proofreader.shared(this).lastFailure.takeUnless { checker.known(asked) }
            main.post { if (round == generation) settle(asked, found, failure) }
        }
    }

    private fun settle(asked: String, found: List<Issue>, failure: CheckResult.Failed?) {
        main.removeCallbacks(showChecking)
        checked = asked
        model.text = asked
        model.issues = apart(found).filter { key(asked, it) !in ignored }
        model.index = 0
        model.badge = when {
            model.issues.isNotEmpty() -> Badge.Count(model.issues.size)
            failure != null -> Badge.Failed(failure.error, failure.resetsAt)
            else -> Badge.Hidden
        }
        place()
    }

    private fun forget() {
        generation++
        main.removeCallbacks(check)
        main.removeCallbacks(showChecking)
        field = null
        text = ""
        checked = null
        panelOpen = false
        ignored.clear()
        model.badge = Badge.Hidden
        model.issues = emptyList()
        overlay?.hidePanel()
        overlay?.hideBubble()
    }

    private fun place() {
        val overlay = overlay ?: return
        val node = field ?: return
        val bounds = Rect().also(node::getBoundsInScreen)
        val box = Box(bounds.left, bounds.top, bounds.right, bounds.bottom)
        val screen = screenSize()
        val floor = keyboardTop() ?: screen.y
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

    @Suppress("DEPRECATION")
    private fun screenSize(): Point = Point().also { getSystemService(WindowManager::class.java).defaultDisplay.getRealSize(it) }

    private fun keyboardTop(): Int? =
        windows.firstOrNull { it.type == AccessibilityWindowInfo.TYPE_INPUT_METHOD }?.let { Rect().also(it::getBoundsInScreen).top }

    private fun dp(value: Int): Int = (value * resources.displayMetrics.density).toInt()

    private fun key(text: String, issue: Issue): String = "${issue.original}\u0000${issue.suggestion}\u0000${around(text, issue.start, issue.end)}"

    // Reads the field again and says whether it still holds the text that was checked, checking anew when it does not.
    private fun unchanged(): Boolean {
        val node = field ?: return false
        if (!node.refresh()) {
            forget()
            return false
        }
        val now = node.text?.toString().orEmpty()
        if (now == text && checked == text) return true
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
        checked = value
        model.text = value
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
        model.index = model.index.coerceAtMost(model.issues.lastIndex).coerceAtLeast(0)
        model.badge = if (model.issues.isEmpty()) Badge.Hidden else Badge.Count(model.issues.size)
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
        if (collapse && checked == text) model.issues.getOrNull(model.index)?.let { select(it.end, it.end) }
    }

    override fun open() {
        when (model.badge) {
            is Badge.Count -> {
                if (checked != text || model.issues.isEmpty()) return check()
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
        val applied = applyOne(text, issue, model.issues) ?: return changed()
        if (!write(applied.text)) {
            model.refused = true
            return
        }
        model.issues = applied.rest
        moveOn(issue.start + issue.suggestion.length)
    }

    override fun ignore() {
        val issue = model.issues.getOrNull(model.index) ?: return
        ignored += key(text, issue)
        model.issues = model.issues - issue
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
        val fixed = applyIssues(text, model.issues)
        if (!write(fixed)) {
            model.refused = true
            return
        }
        model.issues = emptyList()
        moveOn(fixed.length)
    }

    override fun close() {
        closePanel(collapse = true)
        place()
    }

    override fun retry() {
        Proofreader.shared(this).retryNow()
        closePanel(collapse = false)
        check()
    }

    override fun openSettings() {
        closePanel(collapse = false)
        place()
        startActivity(Intent(this, SettingsActivity::class.java).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK))
    }
}
