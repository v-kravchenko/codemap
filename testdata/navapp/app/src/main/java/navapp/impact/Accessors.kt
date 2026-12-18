package navapp.impact

import android.os.Bundle
import androidx.fragment.app.FragmentActivity

// A private member a nested class calls goes through Kotlin's `access$greet`, whose line table holds
// the class's header: a change to the header is no change to greet, and the accessor's uses read on
// greet's line.

class HeaderActivity : FragmentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        window.decorView.post(
            object : Runnable {
                override fun run() = greet()
            },
        )
    }

    private fun greet() {
        Session.listen()
    }
}
