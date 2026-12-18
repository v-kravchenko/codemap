package navapp.impact

import android.app.Activity
import android.os.Bundle
import androidx.fragment.app.FragmentActivity

// A base Activity's callback ends a timed-out session: a change to Timeout.check reaches the screens
// extending TimedActivity, not ReceiptActivity, whose code only names the base's type (a cast).

abstract class TimedActivity : FragmentActivity() {
    override fun onUserInteraction() {
        super.onUserInteraction()
        Timeout.check()
    }
}

class TimedOneActivity : TimedActivity()

object Timeout {
    fun check() {}
}

fun timedOf(activity: Activity): TimedActivity? = activity as? TimedActivity

class ReceiptActivity : FragmentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        timedOf(this)
    }
}
