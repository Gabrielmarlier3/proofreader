package dev.marliere.proofreader.bubble

private const val LONGEST_FIELD = 20_000

data class Box(val left: Int, val top: Int, val right: Int, val bottom: Int)

data class FieldFacts(val packageName: String, val editable: Boolean, val password: Boolean, val showingHint: Boolean, val text: String)

data class Spot(val x: Int, val y: Int)

data class PanelSpot(val above: Boolean, val offset: Int, val maxHeight: Int)

// Whether the bubble watches a field: an editable one of another app with some text, never a password.
fun watches(field: FieldFacts, ownPackage: String): Boolean =
    field.editable && !field.password && !field.showingHint && field.packageName != ownPackage &&
        field.text.isNotBlank() && field.text.length <= LONGEST_FIELD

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
