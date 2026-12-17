package navapp.late

import android.content.Intent
import android.os.Bundle
import androidx.activity.viewModels
import androidx.fragment.app.FragmentActivity
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.CoroutineExceptionHandler
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import navapp.auto.AppContext

// StartViewModel opens NextActivity from start(), which StartActivity's onCreate calls, and from
// handleError(), which its base runs on a failure. StartActivity only makes the ViewModel the
// second runs on: nav-path explains the step by the call from onCreate, though its code is longer.

abstract class LaunchingViewModel : ViewModel() {
    val handler = CoroutineExceptionHandler { _, e -> handleError(e) }

    open fun handleError(e: Throwable) {}

    protected inline fun launchSafely(crossinline block: suspend () -> Unit) {
        viewModelScope.launch(handler) { block() }
    }
}

class StartViewModel : LaunchingViewModel() {
    fun start() {
        launchSafely {
            delay(10)
            next()
        }
    }

    override fun handleError(e: Throwable) = next()

    private fun next() = AppContext.get.startActivity(Intent(AppContext.get, NextActivity::class.java))
}

class StartActivity : FragmentActivity() {
    private val vm: StartViewModel by viewModels()

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        vm.start()
    }
}

class NextActivity : FragmentActivity()
