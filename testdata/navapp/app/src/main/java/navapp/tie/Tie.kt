package navapp.tie

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.compose.material3.Button
import androidx.compose.material3.Text
import androidx.navigation.compose.NavHost
import androidx.navigation.compose.composable
import androidx.navigation.compose.rememberNavController
import kotlinx.serialization.Serializable

@Serializable data object TieAlpha

@Serializable data object TieStart

@Serializable data object TieTarget

// Two tabs open TieTarget and the Activity opens both at the same cost: the way goes through the
// start destination, where the user already is, not through the one first by name.
class TieActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        setContent {
            val nav = rememberNavController()
            Button(onClick = { nav.navigate(TieAlpha) }) { Text("alpha") }
            NavHost(nav, startDestination = TieStart) {
                composable<TieStart> { Button(onClick = { nav.navigate(TieTarget) }) { Text("target") } }
                composable<TieAlpha> { Button(onClick = { nav.navigate(TieTarget) }) { Text("target") } }
                composable<TieTarget> { Text("target") }
            }
        }
    }
}
