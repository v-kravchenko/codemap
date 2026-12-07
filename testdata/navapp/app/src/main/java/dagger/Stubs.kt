package dagger

// Stand-ins for Dagger's annotations: codemap knows a hand-written module by them, by name only.

@Target(AnnotationTarget.CLASS)
annotation class Module

@Target(AnnotationTarget.FUNCTION)
annotation class Provides
