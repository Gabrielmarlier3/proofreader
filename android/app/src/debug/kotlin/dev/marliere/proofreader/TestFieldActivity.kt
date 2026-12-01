package dev.marliere.proofreader

import android.app.Activity
import android.os.Bundle
import android.text.InputType
import android.widget.EditText

// A plain text field for trying the spell checker and the bubble on a device, only in debug builds.
class TestFieldActivity : Activity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        val field = EditText(this)
        field.inputType = InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_FLAG_MULTI_LINE or InputType.TYPE_TEXT_FLAG_CAP_SENTENCES
        field.textSize = 20f
        field.setPadding(32, 200, 32, 32)
        setContentView(field)
        field.requestFocus()
    }
}
