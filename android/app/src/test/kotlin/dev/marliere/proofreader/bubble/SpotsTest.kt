package dev.marliere.proofreader.bubble

import android.text.InputType
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class SpotsTest {
    private val own = "dev.marliere.proofreader"
    private val field = FieldFacts("com.whatsapp", editable = true, password = false, showingHint = false, text = "Eu vou amanha.")

    @Test
    fun watchesAnEditableFieldOfAnotherAppWithText() {
        assertTrue(watches(field, own))
    }

    @Test
    fun leavesPasswordsHintsEmptyFieldsAndItsOwnScreensAlone() {
        assertFalse(watches(field.copy(password = true), own))
        assertFalse(watches(field.copy(showingHint = true), own))
        assertFalse(watches(field.copy(text = "  "), own))
        assertFalse(watches(field.copy(editable = false), own))
        assertFalse(watches(field.copy(packageName = own), own))
        assertFalse(watches(field.copy(text = "a".repeat(20_001)), own))
    }

    @Test
    fun leavesEmailAddressNumberAndPhoneFieldsAlone() {
        val text = InputType.TYPE_CLASS_TEXT
        assertTrue(watches(field.copy(inputType = text or InputType.TYPE_TEXT_FLAG_MULTI_LINE or InputType.TYPE_TEXT_VARIATION_SHORT_MESSAGE), own))
        assertFalse(watches(field.copy(inputType = text or InputType.TYPE_TEXT_VARIATION_EMAIL_ADDRESS), own))
        assertFalse(watches(field.copy(inputType = text or InputType.TYPE_TEXT_VARIATION_URI), own))
        assertFalse(watches(field.copy(inputType = text or InputType.TYPE_TEXT_VARIATION_WEB_PASSWORD), own))
        assertFalse(watches(field.copy(inputType = InputType.TYPE_CLASS_NUMBER), own))
        assertFalse(watches(field.copy(inputType = InputType.TYPE_CLASS_PHONE), own))
    }

    @Test
    fun putsTheBubbleOnTheTopRightCornerOfTheField() {
        assertEquals(Spot(600, 960), bubbleSpot(Box(40, 1000, 680, 1100), size = 80, screenWidth = 720, floor = 1500))
    }

    @Test
    fun keepsTheBubbleOnScreenAndAboveTheKeyboard() {
        assertEquals(Spot(0, 0), bubbleSpot(Box(0, 10, 50, 60), size = 80, screenWidth = 720, floor = 1500))
        assertEquals(Spot(600, 820), bubbleSpot(Box(40, 1300, 680, 1400), size = 80, screenWidth = 720, floor = 900))
    }

    @Test
    fun putsThePanelAboveAFieldThatSitsOnTheKeyboard() {
        val spot = panelSpot(Box(0, 800, 720, 880), top = 60, floor = 900, screenHeight = 1520, gap = 16, least = 300)
        assertEquals(PanelSpot(above = true, offset = 1520 - 800 + 16, maxHeight = 740 - 32), spot)
    }

    @Test
    fun putsThePanelBelowAFieldAtTheTop() {
        val spot = panelSpot(Box(0, 100, 720, 200), top = 60, floor = 900, screenHeight = 1520, gap = 16, least = 300)
        assertEquals(PanelSpot(above = false, offset = 216, maxHeight = 700 - 32), spot)
    }

    @Test
    fun putsThePanelOverTheFieldRightAboveTheKeyboardWhenNoSideHasRoom() {
        val spot = panelSpot(Box(0, 100, 720, 880), top = 60, floor = 900, screenHeight = 1520, gap = 16, least = 300)
        assertEquals(PanelSpot(above = true, offset = 1520 - 900 + 16, maxHeight = 900 - 60 - 32), spot)
    }

    @Test
    fun joinsTheCharactersOfAnIssueIntoOneStrokePerLine() {
        val line1 = listOf(Stroke(100f, 50f, 110f, 70f), Stroke(110f, 50f, 120f, 70f), null, Stroke(120f, 52f, 130f, 70f))
        val line2 = listOf(Stroke(10f, 80f, 20f, 100f), Stroke(20f, 80f, 30f, 100f))
        val field = Box(0, 40, 720, 400)
        assertEquals(listOf(Stroke(100f, 50f, 130f, 70f), Stroke(10f, 80f, 30f, 100f)), strokes(line1 + line2, field))
        assertEquals(emptyList<Stroke>(), strokes(listOf(null, Stroke(5f, 5f, 5f, 9f)), field))
    }

    @Test
    fun takesABoxAsBigAsTheFieldAsNoPositionYet() {
        val field = Box(16, 182, 716, 434)
        assertEquals(emptyList<Stroke>(), strokes(listOf(Stroke(16f, 182f, 716f, 434f), Stroke(16f, 182f, 716f, 434f)), field))
    }

    @Test
    fun leavesOutTheFieldSizedBoxOfTheSecondLetterOfALigature() {
        val field = Box(32, 352, 688, 774)
        val ficou = listOf(Stroke(214f, 490f, 234f, 532f), Stroke(32f, 352f, 688f, 774f), Stroke(234f, 490f, 252f, 532f), Stroke(250f, 490f, 272f, 532f), Stroke(270f, 490f, 290f, 532f))
        assertEquals(listOf(Stroke(214f, 490f, 290f, 532f)), strokes(ficou, field))
    }

    @Test
    fun keepsOnlyThePartOfAStrokeInsideTheFieldAndAboveTheKeyboard() {
        val field = Box(40, 100, 680, 300)
        assertEquals(Stroke(40f, 120f, 90f, 140f), clip(Stroke(20f, 120f, 90f, 140f), field, floor = 900))
        assertEquals(null, clip(Stroke(60f, 80f, 90f, 99f), field, floor = 900))
        assertEquals(null, clip(Stroke(60f, 280f, 90f, 310f), field, floor = 900))
        assertEquals(null, clip(Stroke(60f, 200f, 90f, 220f), field, floor = 210))
    }

    @Test
    fun waitsBrieflyOnlyRightAfterASentenceEndsAtTheCursor() {
        val text = "A gente voltou cedo."
        assertEquals(250L, pauseFor(text, text.length, 250, 1200))
        assertEquals(250L, pauseFor("$text ", text.length + 1, 250, 1200))
        assertEquals(1200L, pauseFor(text, 14, 250, 1200))
        assertEquals(1200L, pauseFor("A gente voltou", 14, 250, 1200))
        assertEquals(250L, pauseFor(text, null, 250, 1200))
    }
}
