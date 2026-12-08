package navapp.pager

import android.os.Bundle
import androidx.fragment.app.DialogFragment
import androidx.fragment.app.Fragment
import androidx.fragment.app.FragmentActivity
import androidx.viewpager2.adapter.FragmentStateAdapter
import androidx.viewpager2.widget.ViewPager2

// A ViewPager2 host: the adapter makes the pages in createFragment, which the framework calls, so
// nothing in the code calls it from the Activity; the Activity whose code makes a fragment hosts it,
// unless two Activities make it.

class FeedFragment : Fragment()

class NewsFragment : Fragment()

class PagesAdapter(activity: FragmentActivity) : FragmentStateAdapter(activity) {
    override fun getItemCount() = 2

    override fun createFragment(position: Int): Fragment = if (position == 0) FeedFragment() else NewsFragment()
}

class PagerActivity : FragmentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        val pager = ViewPager2(this)
        pager.adapter = PagesAdapter(this)
        setContentView(pager)
        PageTipDialog().show(supportFragmentManager, null)
        SharedTipDialog().show(supportFragmentManager, null)
    }
}

// a base screen: its subclass's super() does not make it, so PagerActivity does not host it
open class NoticeDialog : DialogFragment()

class PageTipDialog : NoticeDialog()

// made by two Activities: no host
class SharedTipDialog : DialogFragment()

class PagerHelpActivity : FragmentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        SharedTipDialog().show(supportFragmentManager, null)
    }
}
