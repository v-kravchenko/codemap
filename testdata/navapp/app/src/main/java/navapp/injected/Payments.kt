package navapp.injected

import android.os.Bundle
import android.view.View
import dagger.Component
import dagger.Module
import dagger.android.AndroidInjector
import dagger.android.ContributesAndroidInjector
import dagger.android.DispatchingAndroidInjector
import dagger.android.support.AndroidSupportInjectionModule
import dagger.android.support.DaggerAppCompatActivity
import dagger.android.support.DaggerFragment
import javax.inject.Inject

// dagger-android: the screens extend its library bases (the dagger-android preset names them), and
// Dagger generates the glue that injects them (PaymentsFragment_MembersInjector, DaggerPaymentsComponent).

class PaymentsRepository @Inject constructor() {
    fun load(): List<String> = listOf("rent")
}

abstract class InjectedFragment : DaggerFragment()

class PaymentsFragment : InjectedFragment() {
    @Inject lateinit var payments: PaymentsRepository

    override fun onViewCreated(view: View, savedInstanceState: Bundle?) {
        super.onViewCreated(view, savedInstanceState)
        payments.load()
    }
}

class PaymentsActivity : DaggerAppCompatActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        supportFragmentManager.beginTransaction().replace(android.R.id.content, PaymentsFragment()).commit()
    }
}

@Module
abstract class PaymentsScreens {
    @ContributesAndroidInjector abstract fun paymentsActivity(): PaymentsActivity

    @ContributesAndroidInjector abstract fun paymentsFragment(): PaymentsFragment
}

@Component(modules = [AndroidSupportInjectionModule::class, PaymentsScreens::class])
interface PaymentsComponent : AndroidInjector<PaymentsInjected>

// what the component injects, as a DaggerApplication would: the injectors of the screens
class PaymentsInjected {
    @Inject lateinit var injector: DispatchingAndroidInjector<Any>
}
