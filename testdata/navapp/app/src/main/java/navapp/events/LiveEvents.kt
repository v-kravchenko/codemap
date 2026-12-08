package navapp.events

import androidx.compose.material3.Button
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.lifecycle.LiveData
import androidx.lifecycle.MutableLiveData
import androidx.lifecycle.Observer
import androidx.lifecycle.ViewModel
import androidx.navigation.compose.NavHost
import androidx.navigation.compose.composable
import androidx.navigation.compose.rememberNavController
import kotlinx.serialization.Serializable

// A ViewModel hands the route over LiveData and the screen navigates to whatever comes: the
// nav-events preset, its setValue and postValue.

@Serializable data object Shop

@Serializable data object Basket

@Serializable data object Checkout

class ShopViewModel : ViewModel() {
    private val _events = MutableLiveData<Any>()
    val events: LiveData<Any> get() = _events

    fun onBasket() {
        _events.value = Basket
    }

    fun onCheckout() {
        _events.postValue(Checkout)
    }
}

@Composable
fun ShopApp() {
    val nav = rememberNavController()
    NavHost(nav, startDestination = Shop) {
        composable<Shop> { ShopScreen(ShopViewModel(), onRoute = { nav.navigate(it) }) }
        composable<Basket> { Text("basket") }
        composable<Checkout> { Text("checkout") }
    }
}

@Composable
fun ShopScreen(viewModel: ShopViewModel, onRoute: (Any) -> Unit) {
    DisposableEffect(viewModel) {
        val observer = Observer<Any> { onRoute(it) }
        viewModel.events.observeForever(observer)
        onDispose { viewModel.events.removeObserver(observer) }
    }
    Button(onClick = viewModel::onBasket) { Text("basket") }
    Button(onClick = viewModel::onCheckout) { Text("checkout") }
}
