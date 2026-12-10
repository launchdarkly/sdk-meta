---
id: android-client-sdk/observability/mask-by-resource-id-kotlin
sdk: android-client-sdk
kind: reference
lang: kotlin
file: app/src/main/java/com/launchdarkly/hello_android/Snippet.kt
description: "Android observability plugin: Mask by resource ID (Kotlin)"
validation:
  scaffold: android-client-sdk/scaffolds/kotlin-observability
---

```kotlin
import com.launchdarkly.observability.replay.PrivacyProfile
import com.launchdarkly.observability.replay.ReplayOptions
import com.launchdarkly.observability.replay.view
import com.launchdarkly.observability.replay.plugin.SessionReplay

val sessionReplay = SessionReplay(
    ReplayOptions(
        privacyProfile = PrivacyProfile(
            maskTextInputs = true,
            maskViews = listOf(
                view(android.widget.ImageView::class),
                view("android.widget.EditText"),
            ),
            maskWebViews = true,
            maskXMLViewIds = listOf(
                "@+id/password",
                "credit_card_number",
            ),
            unmaskXMLViewIds = listOf(
                "@+id/greeting",
            ),
        )
    )
)
```
