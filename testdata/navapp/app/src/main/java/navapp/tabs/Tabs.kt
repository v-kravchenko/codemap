package navapp.tabs

import android.content.Intent
import androidx.compose.material3.Button
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.platform.LocalContext
import androidx.lifecycle.ViewModel
import androidx.navigation.NavGraphBuilder
import androidx.navigation.compose.NavHost
import androidx.navigation.compose.composable
import androidx.navigation.compose.rememberNavController
import dagger.Module
import dagger.Provides
import kotlinx.serialization.Serializable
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
    fun title(): String = "home"
}

@Composable
fun TabHomeScreen(viewModel: TabHomeViewModel) {
    val context = LocalContext.current
    Button(onClick = { context.startActivity(Intent(context, HelpActivity::class.java)) }) {
        Text(viewModel.title())
    }
}
