package navapp.custom

import androidx.compose.material3.Button
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.navigation.NavGraphBuilder
import androidx.navigation.compose.NavHost
import androidx.navigation.compose.composable
import androidx.navigation.compose.navigation
import androidx.navigation.compose.rememberNavController

// A project's own navigation over string routes: a route is an object extending its base class Page
// (navigation.route_bases), a nested graph one extending Section that names its first page
// (navigation.child_bases); the project registers them through its own functions.

abstract class Page {
    open val route: String
        get() = javaClass.name
}

abstract class Section(val firstPage: Page) {
    val route: String
        get() = javaClass.name
}

object Wallet : Page()

object CardList : Page()

object CardLimits : Page()

object Cards : Section(CardList)

fun NavGraphBuilder.page(page: Page, content: @Composable () -> Unit) {
    composable(page.route) { content() }
}

fun NavGraphBuilder.section(section: Section, pages: NavGraphBuilder.() -> Unit) {
    navigation(startDestination = section.firstPage.route, route = section.route, builder = pages)
}

@Composable
fun PagesApp() {
    val nav = rememberNavController()
    NavHost(nav, startDestination = Wallet.route) {
        page(Wallet) { WalletScreen(onCards = { nav.navigate(Cards.route) }) }
        section(Cards) {
            page(CardList) { CardListScreen(onLimits = { nav.navigate(CardLimits.route) }) }
            page(CardLimits) { Text("limits") }
        }
    }
}

@Composable
fun WalletScreen(onCards: () -> Unit) {
    Button(onClick = onCards) { Text("cards") }
}

@Composable
fun CardListScreen(onLimits: () -> Unit) {
    Button(onClick = onLimits) { Text("limits") }
}
