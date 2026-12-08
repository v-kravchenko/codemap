plugins {
    id("com.android.application")
    id("org.jetbrains.kotlin.plugin.compose")
    id("org.jetbrains.kotlin.plugin.serialization")
    id("com.google.devtools.ksp")
}

android {
    namespace = "navapp"
    compileSdk = 37
    defaultConfig {
        applicationId = "navapp"
        minSdk = 24
        targetSdk = 36
    }
    buildFeatures { compose = true }
    buildTypes {
        release {
            applicationIdSuffix = ".release" // a release application id needs a dot
            isMinifyEnabled = true
            proguardFiles(getDefaultProguardFile("proguard-android-optimize.txt"), "proguard-rules.pro")
        }
    }
}

dependencies {
    implementation(platform("androidx.compose:compose-bom-alpha:2026.04.00"))
    implementation("androidx.compose.ui:ui")
    implementation("androidx.compose.material3:material3:1.4.0")
    implementation("androidx.activity:activity-compose:1.13.0")
    implementation("androidx.lifecycle:lifecycle-viewmodel-ktx:2.11.0")
    implementation("androidx.navigation:navigation-compose:2.10.2")
    implementation("androidx.navigation:navigation-fragment-ktx:2.10.2")
    implementation("androidx.navigation3:navigation3-runtime:1.3.0-alpha02")
    implementation("androidx.navigation3:navigation3-ui:1.3.0-alpha02")
    implementation("org.jetbrains.kotlinx:kotlinx-serialization-json:1.11.0")
    implementation("androidx.work:work-runtime-ktx:2.11.2")
    implementation("androidx.viewpager2:viewpager2:1.1.0")
    // dagger-android: its screen bases live in the library, its generated glue in the app's classes
    implementation("com.google.dagger:dagger:2.60.1")
    implementation("com.google.dagger:dagger-android-support:2.60.1")
    ksp("com.google.dagger:dagger-compiler:2.60.1")
    ksp("com.google.dagger:dagger-android-processor:2.60.1")
}
