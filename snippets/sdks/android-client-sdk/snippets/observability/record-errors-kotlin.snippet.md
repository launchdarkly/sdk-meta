---
id: android-client-sdk/observability/record-errors-kotlin
sdk: android-client-sdk
kind: reference
lang: kotlin
file: app/src/main/java/com/launchdarkly/hello_android/Snippet.kt
description: "Android observability plugin: Record custom errors (Kotlin)"
validation:
  scaffold: android-client-sdk/scaffolds/kotlin-observability
---

```kotlin
import com.launchdarkly.observability.sdk.LDObserve
import io.opentelemetry.api.common.AttributeKey
import io.opentelemetry.api.common.Attributes

try {
    processPayment()
} catch (e: Exception) {
    // recordError takes an Error, so wrap the caught exception
    LDObserve.recordError(
        Error(e),
        Attributes.of(
            AttributeKey.stringKey("component"), "payment",
            AttributeKey.stringKey("error_code"), "PAYMENT_FAILED"
        )
    )
}
```
