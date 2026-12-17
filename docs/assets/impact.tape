# The README's picture: codemap impact on Now in Android (github.com/android/nowinandroid), with no
# codemap.yml. In a checkout of it, after ./gradlew assembleDemoDebug and codemap build, with codemap
# on PATH: vhs /path/to/codemap/docs/assets/impact.tape writes impact.png there.
Output impact.gif

Set Shell bash
Set FontFamily "Fira Code"
Set FontSize 16
Set Width 1500
Set Height 510
Set Padding 18
Set Margin 22
Set MarginFill "#45475a"
Set WindowBar Colorful
Set BorderRadius 10
Set Theme "Catppuccin Mocha"

Hide
Type "export PS1='$ ' && clear"
Enter
Show
Type "codemap impact UserDataRepository.setNewsResourceViewed"
Enter
Sleep 1s
Screenshot impact.png
