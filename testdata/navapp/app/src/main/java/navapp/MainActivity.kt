package navapp

import android.content.Intent
import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import navapp.custom.PagesApp
import navapp.events.ShopApp
import navapp.nav3dsl.Nav3DslApp
import navapp.nav3when.Nav3WhenApp
import navapp.sections.SectionsApp
import navapp.strings.StringApp
import navapp.tabs.TabsApp
import navapp.typed.TypedApp
import navapp.views.ViewsActivity

class MainActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        setContent {
            when (intent.getIntExtra("app", 0)) {
                0 -> TypedApp()
                1 -> StringApp()
                2 -> Nav3DslApp()
                3 -> Nav3WhenApp()
                4 -> SectionsApp()
                5 -> TabsApp()
                6 -> startActivity(Intent(this, navapp.auto.WaitActivity::class.java))
                7 -> startActivity(Intent(this, navapp.auto.OrdersActivity::class.java))
                8 -> startActivity(Intent(this, navapp.auto.NestedWaitActivity::class.java))
                9 -> startActivity(Intent(this, navapp.auto.BusWaitActivity::class.java))
                10 -> startActivity(Intent(this, navapp.auto.TapWaitActivity::class.java))
                11 -> startActivity(Intent(this, navapp.auto.InboxActivity::class.java))
                12 -> ShopApp()
                13 -> PagesApp()
                14 -> startActivity(Intent(this, navapp.injected.PaymentsActivity::class.java))
                15 -> startActivity(Intent(this, navapp.pager.PagerActivity::class.java))
                else -> startActivity(Intent(this, ViewsActivity::class.java))
            }
        }
    }
}
