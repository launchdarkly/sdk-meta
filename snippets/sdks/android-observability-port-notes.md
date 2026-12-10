# Android observability plugin port notes

Source: `ld-docs-private/mintlify/sdk/observability/android.mdx`, the
LaunchDarkly Android observability plugin (EAP) reference page, 42 code
blocks. Snippets live in `android-client-sdk/snippets/observability/`.

## Coverage

Every code block on the page has a canonical snippet. The page includes
the product analytics section (`ObservabilityOptions.Analytics`), the
manual instrumentation section (metrics, logs, errors, traces, `track`,
`trackScreenView`), custom screen names (`LDScreenNameProvider`), masking
by resource ID (`maskXMLViewIds` / `unmaskXMLViewIds`), and the
distributed-tracing blocks in the plugin's map-based style
(`startSpan(name, properties = mapOf(...))`, 1-arg `startSpan(name)`).

- `ObservabilityOptions.Analytics` fields: `taps`, `trackEvents`,
  `screenViews`, `appLifecycle`, `appLaunch`.
- Scaffold stubs stand in for the application code that fragments call:
  `performDatabaseQuery()` (record-traces) and `processPayment()`
  (record-errors). The Kotlin scaffold imports `ComponentActivity` for the
  custom screen name fragment, and the Java scaffold imports
  `java.util.HashMap` / `Map` for the Java tracing fragments.

## Validation

Real type-check against the published plugin
`com.launchdarkly:launchdarkly-observability-android`, at the version that
`validators/shared/versions/sdks.env` pins (`@0.71`, which resolves to
0.71.0):

- **Kotlin + Java blocks**: the `android-client` validator (Kotlin 1.8,
  `compileDebug{Kotlin,JavaWithJavac}`) with the plugin, opentelemetry-api
  1.51.0 and okhttp added. The `kotlin-observability`,
  `kotlin-observability-coroutine` and `java-observability` scaffolds import
  the OTel types explicitly, not by wildcard: the plugin aar ships a
  `com.launchdarkly.observability.replay.Attributes` that otherwise shadows
  `io.opentelemetry.api.common.Attributes` for the unqualified name the
  fragments use.
- **Compose / View masking blocks**: the dedicated `android-compose`
  validator (Kotlin 2.0.21 + Compose 1.7.x). The plugin's Compose masking
  API (`Modifier.ldMask()`) is built against Compose 1.7.x, which carries
  Kotlin 2.0 metadata that the Kotlin 1.8 android-client validator cannot
  read. The View masking block's `R.layout.activity_login` / `R.id.password`
  resolve against a layout baked into that validator. Its base image,
  toolchain and SDK versions come from the shared version files.

## Snippet fixes (reconciled to the plugin API / valid code)

- `Instrumentations(activityLifecycle = ...)` -> `userTaps` / `screens`
  (the plugin has no `activityLifecycle` parameter).
- `ReplayOptions(capturePeriodMillis = ...)` -> removed (no such
  parameter; the capture rate option is `frameRate`).
- The "log with context" tracing fragment was truncated in the docs
  (`span.en`) -> `span.end()`.
- Install blocks pin the plugin version that the validator compiles
  against, not the docs' 0.21.0.
- Java blocks written in Kotlin syntax -> valid Java:
  `Collections.<Plugin>singletonList(new Observability(app, mobileKey))`,
  and `ObservabilityOptions.builder()...build()` in place of Kotlin named
  arguments.
- Java tracing calls -> `LDObserve.Companion.startSpan(...)` (see below).
- Record errors: the docs pass a caught `Exception` to
  `LDObserve.recordError`, which does not compile (see below). The snippet
  wraps it: `LDObserve.recordError(Error(e), attributes)`.

## Plugin API gaps (worth an SDK follow-up)

- `LDObserve` is a companion object with no `@JvmStatic` on `startSpan`,
  `recordLog` and the other recording methods, so Java must call
  `LDObserve.Companion.startSpan(...)`. Without `.Companion`, javac reports
  "non-static method startSpan(...) cannot be referenced from a static
  context".
- `Observe.recordError` takes `kotlin.Error` (`java.lang.Error`), not
  `Throwable`. Application code usually catches `Exception`, which the
  method does not accept. The plugin README shows
  `recordError(Exception(...), ...)` too, which does not compile. A
  `Throwable` overload would let the docs pass the caught exception and
  keep its type in `exception.type`.

## Not validated (rendered from canonical only)

- The two Gradle dependency install blocks (Android AAR coordinates cannot
  be resolved by the shell-install plain-JVM gradle project; the
  android-client validator compiles against these exact artifacts).
- The two byte-buddy instrumentation Gradle config blocks and the W3C
  trace-context HTTP header example (build config / headers, not code).
