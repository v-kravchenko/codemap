#!/usr/bin/env bash
# Compiles the fixture and packs its classes into classes.zip, which navigation_test.go reads; the
# release build's R8 mapping goes to crash/mapping.txt, for the obfuscated crash traces.
# Needs the Android SDK (local.properties or ANDROID_HOME); gw queues the build when it is installed.
set -euo pipefail
cd "$(dirname "$0")"
tasks=(:app:compileDebugJavaWithJavac :app:minifyReleaseWithR8 -q)
if command -v gw >/dev/null; then gw "${tasks[@]}"; else ./gradlew "${tasks[@]}"; fi
# the Kotlin classes, then the Java ones Dagger generates (javac's output holds only those)
rm -f classes.zip
for classes in app/build/intermediates/built_in_kotlinc/debug/compileDebugKotlin/classes \
  app/build/intermediates/javac/debug/compileDebugJavaWithJavac/classes; do
  (cd "$classes" && find . -name '*.class' | sort | zip -q -X -@ "$OLDPWD/classes.zip")
done
# the obfuscated trace names classes as the last mapping did: rename them as this one does
renames=$(awk '/^navapp\./ { sub(/:$/, "", $3); print $3, $1 }' crash/mapping.txt)
# only the fixture's classes: the libraries' would make it 24 MB
awk '/^#/ && !c { print; next } /^[^ #]/ { c = 1; keep = /^navapp\./ } keep' \
  app/build/intermediates/mapping/release/minifyReleaseWithR8/mapping.txt > crash/mapping.txt
# one pass, so a class renamed to the old name of another is not renamed twice
awk -v renames="$renames" '
  FNR == NR { if ($1 ~ /^navapp\./ && $2 == "->") { sub(/:$/, "", $3); now[$1] = $3 }; next }
  FNR == 1 { n = split(renames, l, "\n"); for (i = 1; i <= n; i++) { split(l[i], f, " "); if (f[2] in now) to[f[1]] = now[f[2]] } }
  match($0, /at [^ (]+\(/) {
    frame = substr($0, RSTART + 3, RLENGTH - 4); cls = frame; sub(/\.[^.]*$/, "", cls)
    if (cls in to) $0 = substr($0, 1, RSTART + 2) to[cls] substr(frame, length(cls) + 1) "(" substr($0, RSTART + RLENGTH)
  }
  { print }' crash/mapping.txt crash/invoice-r8.txt > crash/invoice-r8.txt.new
mv crash/invoice-r8.txt.new crash/invoice-r8.txt
