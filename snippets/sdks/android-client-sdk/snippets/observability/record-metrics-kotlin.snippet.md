---
id: android-client-sdk/observability/record-metrics-kotlin
sdk: android-client-sdk
kind: reference
lang: kotlin
file: app/src/main/java/com/launchdarkly/hello_android/Snippet.kt
description: "Android observability plugin: Record custom metrics (Kotlin)"
validation:
  scaffold: android-client-sdk/scaffolds/kotlin-observability
---

```kotlin
import com.launchdarkly.observability.sdk.LDObserve
import com.launchdarkly.observability.interfaces.Metric

// Record a raw measurement
LDObserve.recordMetric(Metric("user_actions", 1.0))

// Record a monotonically increasing counter
LDObserve.recordCount(Metric("api_calls", 1.0))

// Increment a counter
LDObserve.recordIncr(Metric("page_views", 1.0))

// Record a value distribution
LDObserve.recordHistogram(Metric("response_time", 150.0))

// Record a value that can increase or decrease
LDObserve.recordUpDownCounter(Metric("active_connections", 1.0))
```
