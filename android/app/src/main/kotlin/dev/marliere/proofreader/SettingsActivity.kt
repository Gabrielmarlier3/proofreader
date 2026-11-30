package dev.marliere.proofreader

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawingPadding
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import dev.marliere.proofreader.ui.LocalPalette
import dev.marliere.proofreader.ui.ProofreaderTheme

class SettingsActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        enableEdgeToEdge()
        setContent { ProofreaderTheme { SettingsScreen() } }
    }
}

@Composable
private fun SettingsScreen() {
    val palette = LocalPalette.current
    Column(Modifier.fillMaxSize().background(palette.page).safeDrawingPadding().padding(20.dp)) {
        Text(stringResource(R.string.app_name), color = palette.text, fontSize = 20.sp, fontWeight = FontWeight.SemiBold)
        Text(stringResource(R.string.tagline), color = palette.muted, fontSize = 13.sp)
    }
}
