package navapp.provided

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.compose.material3.Button
import androidx.compose.material3.Text
import androidx.compose.runtime.mutableStateListOf
import androidx.navigation3.runtime.NavKey
import androidx.navigation3.runtime.entryProvider
import androidx.navigation3.ui.NavDisplay
import dagger.Module
import dagger.Provides
import javax.inject.Inject
import kotlinx.serialization.Serializable

// The start key comes from DI: a plain @Provides returns it, the navigator's @Inject constructor
// takes it, the Activity's field holds the navigator; nothing names the key where it is shown
// (di.provides, di.inject, decisions/0048).

@Serializable data object PvStart : NavKey

@Serializable data object PvNext : NavKey

class PvNavigator @Inject constructor(start: NavKey) {
    val backStack = mutableStateListOf(start)
}

class ProvidedActivity : ComponentActivity() {
    @Inject lateinit var navigator: PvNavigator

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        setContent {
            NavDisplay(
                backStack = navigator.backStack,
                entryProvider = entryProvider {
                    entry<PvStart> { Button(onClick = { navigator.backStack.add(PvNext) }) { Text("next") } }
                    entry<PvNext> { Text("next") }
                },
            )
        }
    }
}

@Module
object StartModule {
    @Provides
    fun provideStart(): NavKey = PvStart
}
