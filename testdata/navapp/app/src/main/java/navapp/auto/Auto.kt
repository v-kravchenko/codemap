package navapp.auto

import android.content.Context
import android.content.Intent
import android.os.Bundle
import android.view.View
import androidx.activity.viewModels
import androidx.fragment.app.FragmentActivity
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch

// A screen that opens the next one by itself: WaitActivity makes its ViewModel, whose constructor
// starts a coroutine polling a status and opening ReadyActivity. The way a user takes by hand
// (Orders > OrderDetails > Ready) is a step longer, yet nav-path takes it (nav_path.costs.auto).

class WaitActivity : FragmentActivity() {
    private val vm: WaitViewModel by viewModels()
}

class WaitViewModel : ViewModel() {
    init {
        viewModelScope.launch {
            delay(1000)
            AppContext.get.startActivity(Intent(AppContext.get, ReadyActivity::class.java))
        }
    }
}

object AppContext {
    lateinit var get: Context
}

class OrdersActivity : FragmentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        val view = View(this)
        view.setOnClickListener { startActivity(Intent(this, OrderDetailsActivity::class.java)) }
        setContentView(view)
    }
}

class OrderDetailsActivity : FragmentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        val view = View(this)
        view.setOnClickListener { startActivity(Intent(this, ReadyActivity::class.java)) }
        setContentView(view)
    }
}

class ReadyActivity : FragmentActivity()
