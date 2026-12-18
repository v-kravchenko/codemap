package navapp.multibound

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.compose.material3.Button
import androidx.compose.material3.Text
import androidx.compose.runtime.mutableStateListOf
import androidx.navigation3.runtime.EntryProviderScope
import androidx.navigation3.runtime.NavKey
import androidx.navigation3.runtime.entryProvider
import androidx.navigation3.ui.NavDisplay
import dagger.Module
import dagger.Provides
import dagger.multibindings.IntoMap
import dagger.multibindings.IntoSet
import dagger.multibindings.StringKey
import javax.inject.Inject
import kotlinx.serialization.Serializable

// Feature modules add their entries to a Set and a Map DI hands the Activity: no call reaches a
// module from the Activity, only its read of the field DI fills (di.multibinding, decisions/0047).

@Serializable data object MbFeed : NavKey

@Serializable data object MbPost : NavKey

typealias EntryInstaller = EntryProviderScope<NavKey>.() -> Unit

object MbNavigator {
    val backStack = mutableStateListOf<NavKey>(MbFeed)
}

class MultiboundActivity : ComponentActivity() {
    @Inject lateinit var installers: Set<@JvmSuppressWildcards EntryInstaller>

    @Inject lateinit var byName: Map<String, @JvmSuppressWildcards EntryInstaller>

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        setContent {
            NavDisplay(
                backStack = MbNavigator.backStack,
                entryProvider = entryProvider {
                    installers.forEach { it() }
                    byName.values.forEach { it() }
                },
            )
        }
    }
}

@Module
object FeedModule {
    @Provides
    @IntoSet
    fun feedEntries(): EntryInstaller = {
        entry<MbFeed> { Button(onClick = { MbNavigator.backStack.add(MbPost) }) { Text("post") } }
    }
}

@Module
object PostModule {
    @Provides
    @IntoMap
    @StringKey("post")
    fun postEntries(): EntryInstaller = {
        entry<MbPost> { Text("post") }
    }
}
