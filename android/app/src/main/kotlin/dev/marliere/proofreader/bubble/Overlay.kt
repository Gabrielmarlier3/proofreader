package dev.marliere.proofreader.bubble

import android.content.Context
import android.graphics.Canvas
import android.graphics.Paint
import android.graphics.PixelFormat
import android.view.Gravity
import android.view.View
import android.view.WindowManager
import androidx.compose.foundation.IndicationNodeFactory
import androidx.compose.foundation.LocalIndication
import androidx.compose.foundation.interaction.InteractionSource
import androidx.compose.foundation.interaction.PressInteraction
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.drawscope.ContentDrawScope
import androidx.compose.ui.node.DelegatableNode
import androidx.compose.ui.node.DrawModifierNode
import androidx.compose.ui.node.invalidateDraw
import androidx.compose.ui.platform.ComposeView
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.LifecycleRegistry
import androidx.lifecycle.setViewTreeLifecycleOwner
import androidx.savedstate.SavedStateRegistry
import androidx.savedstate.SavedStateRegistryController
import androidx.savedstate.SavedStateRegistryOwner
import androidx.savedstate.setViewTreeSavedStateRegistryOwner
import dev.marliere.proofreader.ui.ProofreaderTheme
import kotlinx.coroutines.launch

// A shade while pressed in place of the ripple, whose view breaks when an overlay window goes away during its animation.
private object PressHighlight : IndicationNodeFactory {
    override fun create(interactionSource: InteractionSource): DelegatableNode = PressNode(interactionSource)
    override fun equals(other: Any?): Boolean = other === this
    override fun hashCode(): Int = 1
}

private class PressNode(private val source: InteractionSource) : Modifier.Node(), DrawModifierNode {
    private var pressed = false

    override fun onAttach() {
        coroutineScope.launch {
            source.interactions.collect { interaction ->
                when (interaction) {
                    is PressInteraction.Press -> pressed = true
                    is PressInteraction.Release, is PressInteraction.Cancel -> pressed = false
                }
                invalidateDraw()
            }
        }
    }

    override fun ContentDrawScope.draw() {
        drawContent()
        if (pressed) drawRect(Color.Black.copy(alpha = 0.08f))
    }
}

// One window drawn over other apps by the accessibility service, holding a piece of Compose.
private class OverlayWindow(context: Context, width: Int, content: @Composable () -> Unit) : SavedStateRegistryOwner {
    private val registry = LifecycleRegistry(this)
    private val saved = SavedStateRegistryController.create(this)
    override val lifecycle: Lifecycle get() = registry
    override val savedStateRegistry: SavedStateRegistry get() = saved.savedStateRegistry

    val view = ComposeView(context)
    private val params = WindowManager.LayoutParams(
        width,
        WindowManager.LayoutParams.WRAP_CONTENT,
        WindowManager.LayoutParams.TYPE_ACCESSIBILITY_OVERLAY,
        WindowManager.LayoutParams.FLAG_NOT_FOCUSABLE or WindowManager.LayoutParams.FLAG_NOT_TOUCH_MODAL or
            WindowManager.LayoutParams.FLAG_LAYOUT_IN_SCREEN or WindowManager.LayoutParams.FLAG_LAYOUT_NO_LIMITS or
            WindowManager.LayoutParams.FLAG_HARDWARE_ACCELERATED,
        PixelFormat.TRANSLUCENT,
    )
    var shown = false
        private set

    init {
        saved.performAttach()
        saved.performRestore(null)
        registry.currentState = Lifecycle.State.RESUMED
        view.setViewTreeLifecycleOwner(this)
        view.setViewTreeSavedStateRegistryOwner(this)
        view.setContent { ProofreaderTheme { CompositionLocalProvider(LocalIndication provides PressHighlight, content = content) } }
    }

    fun show(manager: WindowManager, gravity: Int, x: Int, y: Int) {
        if (shown && params.gravity == gravity && params.x == x && params.y == y) return
        params.gravity = gravity
        params.x = x
        params.y = y
        if (shown) manager.updateViewLayout(view, params) else manager.addView(view, params)
        shown = true
    }

    fun hide(manager: WindowManager) {
        if (!shown) return
        manager.removeView(view)
        shown = false
    }

    fun destroy(manager: WindowManager) {
        hide(manager)
        registry.currentState = Lifecycle.State.DESTROYED
    }
}

data class Mark(val stroke: Stroke, val color: Int, val open: Boolean)

// The underlines of the field, drawn in screen coordinates on a window that lets every touch through to the app.
private class LinesView(context: Context) : View(context) {
    private val paint = Paint(Paint.ANTI_ALIAS_FLAG)
    private val thickness = 2f * resources.displayMetrics.density
    var marks: List<Mark> = emptyList()
        set(value) {
            if (field == value) return
            field = value
            invalidate()
        }

    private val origin = IntArray(2)

    override fun onDraw(canvas: Canvas) {
        getLocationOnScreen(origin)
        canvas.translate(-origin[0].toFloat(), -origin[1].toFloat())
        for (mark in marks) {
            val s = mark.stroke
            if (mark.open) {
                paint.color = (mark.color and 0x00FFFFFF) or 0x29000000
                canvas.drawRect(s.left, s.top, s.right, s.bottom, paint)
            }
            paint.color = mark.color
            canvas.drawRect(s.left, s.bottom - thickness, s.right, s.bottom, paint)
        }
    }
}

// The bubble next to the field and the panel of errors, placed in screen coordinates.
class Overlay(context: Context, model: BubbleModel, actions: BubbleActions) {
    private val manager = context.getSystemService(WindowManager::class.java)
    private val lines = LinesView(context)

    init {
        val params = WindowManager.LayoutParams(
            WindowManager.LayoutParams.MATCH_PARENT,
            WindowManager.LayoutParams.MATCH_PARENT,
            WindowManager.LayoutParams.TYPE_ACCESSIBILITY_OVERLAY,
            WindowManager.LayoutParams.FLAG_NOT_TOUCHABLE or WindowManager.LayoutParams.FLAG_NOT_FOCUSABLE or
                WindowManager.LayoutParams.FLAG_LAYOUT_IN_SCREEN or WindowManager.LayoutParams.FLAG_LAYOUT_NO_LIMITS or
                WindowManager.LayoutParams.FLAG_HARDWARE_ACCELERATED,
            PixelFormat.TRANSLUCENT,
        )
        params.gravity = Gravity.TOP or Gravity.START
        manager.addView(lines, params)
    }
    private val bubble = OverlayWindow(context, WindowManager.LayoutParams.WRAP_CONTENT) { BubbleChip(model, actions) }
    private val panel = OverlayWindow(context, WindowManager.LayoutParams.MATCH_PARENT) { PanelCard(model, actions) }

    val panelShown get() = panel.shown

    fun showBubble(spot: Spot) = bubble.show(manager, Gravity.TOP or Gravity.START, spot.x, spot.y)

    fun hideBubble() = bubble.hide(manager)

    fun showPanel(spot: PanelSpot) = panel.show(manager, (if (spot.above) Gravity.BOTTOM else Gravity.TOP) or Gravity.START, 0, spot.offset)

    fun hidePanel() = panel.hide(manager)

    fun showLines(marks: List<Mark>) {
        lines.marks = marks
    }

    fun destroy() {
        bubble.destroy(manager)
        panel.destroy(manager)
        manager.removeView(lines)
    }
}
