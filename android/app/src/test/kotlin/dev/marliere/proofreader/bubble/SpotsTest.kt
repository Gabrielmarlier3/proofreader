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
}
