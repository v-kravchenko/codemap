package navapp.nav3dsl

import android.net.Uri
import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.compose.material3.Text
import androidx.navigation3.runtime.NavKey
import androidx.navigation3.runtime.deeplink.DeepLinkRequest
import androidx.navigation3.runtime.deeplink.UriDeepLinkMatcher
import androidx.navigation3.runtime.deeplink.invoke
import androidx.navigation3.runtime.entryProvider
import androidx.navigation3.runtime.rememberNavBackStack
import androidx.navigation3.ui.NavDisplay
import kotlinx.serialization.Serializable
import kotlinx.serialization.serializer

// A Navigation 3 deep link: nothing adds Draft or Outbox to a back stack, the matcher decodes the
// key the back stack starts with from the link (the nav3 preset's start).

@Serializable data class Draft(val id: Int) : NavKey

@Serializable data object Outbox : NavKey

@Serializable data object MailHome : NavKey

class MailLinkActivity : ComponentActivity() {
    private val matchers =
        listOf(
            UriDeepLinkMatcher(Uri.parse("https://navapp.example/mail/draft/{id}"), serializer<Draft>()),
            UriDeepLinkMatcher(Uri.parse("https://navapp.example/mail/outbox"), serializer<Outbox>()),
        )

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        val request = DeepLinkRequest(intent)
        val key = matchers.firstNotNullOfOrNull { it.match(request) }?.key ?: MailHome
        setContent {
            val backStack = rememberNavBackStack(key)
            NavDisplay(
                backStack = backStack,
                onBack = { backStack.removeLastOrNull() },
                entryProvider =
                    entryProvider {
                        entry<MailHome> { Text("mail") }
                        entry<Draft> { key -> Text("draft ${key.id}") }
                        entry<Outbox> { Text("outbox") }
                    },
            )
        }
    }
}
