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
