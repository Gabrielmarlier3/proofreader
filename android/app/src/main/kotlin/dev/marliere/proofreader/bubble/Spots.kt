package dev.marliere.proofreader.bubble

import android.text.InputType

private const val LONGEST_FIELD = 20_000
private val skippedClasses = setOf(InputType.TYPE_CLASS_NUMBER, InputType.TYPE_CLASS_PHONE, InputType.TYPE_CLASS_DATETIME)
private val skippedVariations = setOf(
    InputType.TYPE_TEXT_VARIATION_EMAIL_ADDRESS,
    InputType.TYPE_TEXT_VARIATION_WEB_EMAIL_ADDRESS,
    InputType.TYPE_TEXT_VARIATION_URI,
    InputType.TYPE_TEXT_VARIATION_PASSWORD,
    InputType.TYPE_TEXT_VARIATION_VISIBLE_PASSWORD,
    InputType.TYPE_TEXT_VARIATION_WEB_PASSWORD,
)

data class Box(val left: Int, val top: Int, val right: Int, val bottom: Int)

data class FieldFacts(val packageName: String, val editable: Boolean, val password: Boolean, val showingHint: Boolean, val text: String, val inputType: Int = 0)

data class Spot(val x: Int, val y: Int)

data class PanelSpot(val above: Boolean, val offset: Int, val maxHeight: Int)

// Whether the bubble watches a field: an editable one of another app with some prose, never a password, e-mail, address or number.
fun watches(field: FieldFacts, ownPackage: String): Boolean =
    field.editable && !field.password && !field.showingHint && field.packageName != ownPackage && prose(field.inputType) &&
        field.text.isNotBlank() && field.text.length <= LONGEST_FIELD

private fun prose(inputType: Int): Boolean {
    val kind = inputType and InputType.TYPE_MASK_CLASS
    if (kind in skippedClasses) return false
    return kind != InputType.TYPE_CLASS_TEXT || (inputType and InputType.TYPE_MASK_VARIATION) !in skippedVariations
}

// Where the bubble goes: on the top right corner of the field, kept on screen and above the keyboard.
fun bubbleSpot(field: Box, size: Int, screenWidth: Int, floor: Int): Spot {
    val x = (field.right - size).coerceIn(0, (screenWidth - size).coerceAtLeast(0))
    val y = (field.top - size / 2).coerceIn(0, (floor - size).coerceAtLeast(0))
    return Spot(x, y)
}

// Where the panel goes: on the side of the field with room for it, or else right above the keyboard, over the field.
fun panelSpot(field: Box, top: Int, floor: Int, screenHeight: Int, gap: Int, least: Int): PanelSpot {
    val above = field.top - top
    val below = floor - field.bottom
    return when {
        above >= least && above >= below -> PanelSpot(above = true, offset = screenHeight - field.top + gap, maxHeight = above - 2 * gap)
        below >= least -> PanelSpot(above = false, offset = field.bottom + gap, maxHeight = below - 2 * gap)
        else -> PanelSpot(above = true, offset = screenHeight - floor + gap, maxHeight = floor - top - 2 * gap)
    }
}

data class Stroke(val left: Float, val top: Float, val right: Float, val bottom: Float)

// Joins the screen boxes of the characters of one issue into one stroke per line of text, leaving out those off screen and
// those as big as the whole field, which Chrome gives for text it has not laid out yet and for the second letter of a ligature.
fun strokes(boxes: List<Stroke?>, field: Box): List<Stroke> {
    val lines = mutableListOf<Stroke>()
    for (box in boxes) {
        if (box == null || box.right <= box.left || box.bottom <= box.top) continue
        if (box.bottom - box.top >= (field.bottom - field.top) * 0.8f && box.right - box.left >= (field.right - field.left) * 0.8f) continue
        val last = lines.lastOrNull()
        val middle = (box.top + box.bottom) / 2
        if (last != null && middle > last.top && middle < last.bottom) {
            lines[lines.lastIndex] = Stroke(minOf(last.left, box.left), minOf(last.top, box.top), maxOf(last.right, box.right), maxOf(last.bottom, box.bottom))
        } else {
            lines += box
        }
    }
    return lines
}

// The part of a stroke inside the visible field and above the keyboard, or null when nothing of it is.
fun clip(stroke: Stroke, field: Box, floor: Int): Stroke? {
    val left = maxOf(stroke.left, field.left.toFloat())
    val right = minOf(stroke.right, field.right.toFloat())
    val bottom = stroke.bottom
    if (right <= left || bottom <= field.top || bottom > minOf(field.bottom, floor) + 1) return null
    return Stroke(left, maxOf(stroke.top, field.top.toFloat()), right, bottom)
}

// How long to wait before checking a change: briefly right after a sentence ends at the cursor, longer while typing or editing in the middle.
fun pauseFor(text: String, caret: Int?, sentencePause: Long, typingPause: Long): Long {
    val atEnd = caret == null || caret >= text.trimEnd().length
    return if (atEnd && Regex("[.!?…][\"'”’)\\]»]*\\s*$").containsMatchIn(text)) sentencePause else typingPause
}
