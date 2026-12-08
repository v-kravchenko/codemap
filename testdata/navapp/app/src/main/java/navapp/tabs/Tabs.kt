package navapp.tabs

import android.content.Intent
import androidx.compose.material3.Button
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.platform.LocalContext
import androidx.fragment.app.FragmentActivity
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import androidx.navigation.NavGraphBuilder
import androidx.navigation.compose.NavHost
import androidx.navigation.compose.composable
import androidx.navigation.compose.rememberNavController
import dagger.Module
import dagger.Provides
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.launch
import kotlinx.serialization.Serializable
import navapp.auto.AppContext
import navapp.sections.HelpActivity

// A tab registers its route in a hand-written DI module (a multibound graph): the module is not
// generated glue, the content it registers is the tab's screen.

@Serializable data object TabHome

typealias TabGraph = NavGraphBuilder.() -> Unit

// filled by DI in an app; the fixture has none
var tabGraphs: Set<TabGraph> = emptySet()

@Composable
fun TabsApp() {
    val nav = rememberNavController()
    NavHost(nav, startDestination = TabHome) {
        tabGraphs.forEach { it() }
    }
}

@Module
object TabsModule {
    @Provides
    fun provideHomeTab(viewModel: TabHomeViewModel): TabGraph = {
        // captures the module's argument: the content stays in the module's class
        composable<TabHome> { TabHomeScreen(viewModel) }
    }
}

class TabHomeViewModel : ViewModel() {
    init { // the ViewModel opens a screen; only the tab's composable names it, the module registers it
        viewModelScope.launch { TabNews.events.collect { AppContext.get.startActivity(Intent(AppContext.get, TabNewsActivity::class.java)) } }
    }

    fun title(): String = "home"
}

object TabNews {
    val events = MutableSharedFlow<Unit>()
}

class TabNewsActivity : FragmentActivity()

@Composable
fun TabHomeScreen(viewModel: TabHomeViewModel) {
    val context = LocalContext.current
    Button(onClick = { context.startActivity(Intent(context, HelpActivity::class.java)) }) {
        Text(viewModel.title())
    }
}
