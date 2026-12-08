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

// A ViewModel nested in another class opens the next screen by itself as WaitViewModel does.
class NestedWaitActivity : FragmentActivity() {
    private val vm: Poll.StatusViewModel by viewModels()
}

object Poll {
    class StatusViewModel : ViewModel() {
        init {
            viewModelScope.launch {
                delay(1000)
                AppContext.get.startActivity(Intent(AppContext.get, PolledActivity::class.java))
            }
        }
    }
}

class PolledActivity : FragmentActivity()

// The callback a plain (not suspend) lambda: Kotlin 2 makes it a method of the ViewModel itself
// (`_init_$lambda$0`), not a class.
class BusWaitActivity : FragmentActivity() {
    private val vm: BusViewModel by viewModels()
}

object Bus {
    private val listeners = mutableListOf<() -> Unit>()
    fun subscribe(listener: () -> Unit) {
        listeners += listener
    }
}

class BusViewModel : ViewModel() {
    init {
        Bus.subscribe { AppContext.get.startActivity(Intent(AppContext.get, NotifiedActivity::class.java)) }
    }
}

class NotifiedActivity : FragmentActivity()

// Not by itself: the constructor only makes the intent a tap starts later.
class TapWaitActivity : FragmentActivity() {
    private val vm: TapViewModel by viewModels()
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        val view = View(this)
        view.setOnClickListener { vm.next() }
        setContentView(view)
    }
}

class TapViewModel : ViewModel() {
    private val prepared = Intent(AppContext.get, PreparedActivity::class.java)
    fun next() = AppContext.get.startActivity(prepared)
}

class PreparedActivity : FragmentActivity()

// A step through push handling: InboxActivity hands a notification's extras to PushRouter.routePush,
// which codemap.yml lists in nav_path.push_markers, and it opens NoticeActivity; a user does not tap it.
class InboxActivity : FragmentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        PushRouter.routePush(this, intent)
    }
}

object PushRouter {
    fun routePush(context: Context, extras: Intent) {
        if (extras.hasExtra("notice")) context.startActivity(Intent(context, NoticeActivity::class.java))
    }
}

class NoticeActivity : FragmentActivity()
