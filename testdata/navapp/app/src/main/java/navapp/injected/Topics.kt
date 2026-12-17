package navapp.injected

import android.os.Bundle
import androidx.fragment.app.FragmentActivity
import androidx.lifecycle.ViewModel
import javax.inject.Inject

// A class reaches the screens its members reach: TopicsViewModel names GetTopicsUseCase in its
// constructor and calls it there, so a change to GetTopicsUseCase affects TopicsActivity.

class GetTopicsUseCase @Inject constructor() {
    operator fun invoke(): List<String> = listOf("news")
}

class TopicsViewModel @Inject constructor(getTopics: GetTopicsUseCase) : ViewModel() {
    val topics = getTopics()
}

class TopicsActivity : FragmentActivity() {
    @Inject lateinit var viewModel: TopicsViewModel

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        title = viewModel.topics.first()
    }
}
