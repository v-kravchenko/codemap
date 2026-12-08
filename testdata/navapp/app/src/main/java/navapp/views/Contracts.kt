package navapp.views

import android.content.Context
import android.content.Intent
import androidx.activity.result.contract.ActivityResultContract
import androidx.fragment.app.FragmentActivity

// An Activity opened through an ActivityResultContract: the framework calls createIntent on the
// contract a screen makes (SettingsFragment), so the screen opens it.
class PickContract : ActivityResultContract<Unit, String?>() {
    override fun createIntent(context: Context, input: Unit) = Intent(context, PickActivity::class.java)

    override fun parseResult(resultCode: Int, intent: Intent?) = intent?.getStringExtra("picked")
}

class PickActivity : FragmentActivity()

// A contract that is an `object`, nested in the Activity it opens: the screen reading its INSTANCE
// opens it, the code of the Activity's own class does not.
class ScanActivity : FragmentActivity() {
    object Contract : ActivityResultContract<Unit, String?>() {
        override fun createIntent(context: Context, input: Unit) = Intent(context, ScanActivity::class.java)

        override fun parseResult(resultCode: Int, intent: Intent?) = intent?.getStringExtra("scanned")
    }
}

// A contract that is a top-level `object`: made by itself, handed over by who reads its INSTANCE.
object PickAllContract : ActivityResultContract<Unit, String?>() {
    override fun createIntent(context: Context, input: Unit) = Intent(context, PickAllActivity::class.java)

    override fun parseResult(resultCode: Int, intent: Intent?) = intent?.getStringExtra("picked")
}

class PickAllActivity : FragmentActivity()
