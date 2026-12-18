package navapp.scenes

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.compose.material3.Button
import androidx.compose.material3.Text
import androidx.compose.runtime.mutableStateListOf
import androidx.navigation3.runtime.EntryProviderScope
import androidx.navigation3.runtime.NavEntry
import androidx.navigation3.runtime.NavKey
import androidx.navigation3.runtime.entryProvider
import androidx.navigation3.ui.NavDisplay
import dagger.Binds
import dagger.Module
import dagger.multibindings.IntoSet
import javax.inject.Inject
import kotlinx.serialization.Serializable

// Each feature's scene registers its routes when a provider DI makes calls the scene's interface
// over the Set it takes: the routes' host is the screen reading the provider's entries, through
// the interface's abstract methods (Scene.register, SceneEntries.getEntries).

@Serializable data object ScFeed : NavKey

@Serializable data object ScDetail : NavKey

object ScNavigator {
    val backStack = mutableStateListOf<NavKey>(ScFeed)
}

interface Scene {
    fun register(scope: EntryProviderScope<NavKey>)
}

class FeedScene @Inject constructor() : Scene {
    override fun register(scope: EntryProviderScope<NavKey>) = with(scope) {
        entry<ScFeed> { Button(onClick = { ScNavigator.backStack.add(ScDetail) }) { Text("detail") } }
    }
}

class DetailScene @Inject constructor() : Scene {
    override fun register(scope: EntryProviderScope<NavKey>) = with(scope) {
        entry<ScDetail> { Text("detail") }
    }
}

@Module
interface SceneModule {
    @Binds @IntoSet fun feed(scene: FeedScene): Scene

    @Binds @IntoSet fun detail(scene: DetailScene): Scene
}

interface SceneEntries {
    val entries: (NavKey) -> NavEntry<NavKey>
}

// only the generated factory calls its constructor: the Set is the constructor's alone
class SceneEntriesImpl @Inject constructor(
    private val scenes: Set<@JvmSuppressWildcards Scene>,
) : SceneEntries {
    override val entries: (NavKey) -> NavEntry<NavKey> by lazy {
        entryProvider { scenes.forEach { it.register(this) } }
    }
}

class ScenesActivity : ComponentActivity() {
    @Inject lateinit var sceneEntries: SceneEntries

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        setContent { NavDisplay(backStack = ScNavigator.backStack, entryProvider = sceneEntries.entries) }
    }
}

// A base's template method calls its own abstract method on `this`: each subclass hosts its own
// routes, not the other's.

@Serializable data object ScLeft : NavKey

@Serializable data object ScRight : NavKey

object ScSideNavigator {
    val backStack = mutableStateListOf<NavKey>(ScLeft, ScRight)
}

abstract class SceneBaseActivity : ComponentActivity() {
    abstract fun routes(scope: EntryProviderScope<NavKey>)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        setContent { NavDisplay(backStack = ScSideNavigator.backStack, entryProvider = entryProvider { routes(this) }) }
    }
}

class LeftSceneActivity : SceneBaseActivity() {
    override fun routes(scope: EntryProviderScope<NavKey>) = with(scope) {
        entry<ScLeft> { Text("left") }
    }
}

// the override in a base of its own, no screen itself
abstract class RightSceneBase : SceneBaseActivity() {
    override fun routes(scope: EntryProviderScope<NavKey>) = with(scope) {
        entry<ScRight> { Text("right") }
    }
}

class RightSceneActivity : RightSceneBase()

// The template method in a base no screen extends: the screen calling it hosts the routes.

@Serializable data object ScFlow : NavKey

abstract class SceneFlow {
    abstract fun routes(scope: EntryProviderScope<NavKey>)

    fun render(scope: EntryProviderScope<NavKey>) = routes(scope)
}

class OnboardingFlow : SceneFlow() {
    override fun routes(scope: EntryProviderScope<NavKey>) = with(scope) {
        entry<ScFlow> { Text("flow") }
    }
}

object ScFlowNavigator {
    val backStack = mutableStateListOf<NavKey>(ScFlow)
}

class FlowSceneActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        val flow = OnboardingFlow()
        setContent { NavDisplay(backStack = ScFlowNavigator.backStack, entryProvider = entryProvider { flow.render(this) }) }
    }
}
