---
id: android-client-sdk/sdk-info/init
sdk: android-client-sdk
kind: init
lang: kotlin
file: android-client-sdk/init.txt
description: Client initialization snippet for android-client-sdk.
validation:
  scaffold: android-client-sdk/scaffolds/init-runner
  placeholders:
    YOUR_MOBILE_KEY: LAUNCHDARKLY_MOBILE_KEY
---

```kotlin
import com.launchdarkly.sdk.*
import com.launchdarkly.sdk.android.*;
import com.launchdarkly.sdk.android.LDConfig.Builder.AutoEnvAttributes

// This is your mobile key.
val ldConfig = LDConfig.Builder(AutoEnvAttributes.Enabled)
    .mobileKey("YOUR_MOBILE_KEY")
    .build()

// A context is who you're evaluating flags for. 'user' is the default kind, nothing to set up.
// It's set once here. When someone signs in, call identify() with their ID.
// This runs as-is. Before you roll out, replace the key with your signed-in user's ID.
val context = LDContext.create("example-user-key")

// If you don't want to block execution while the SDK tries to get
// latest flags, move this code into an async IO task and await on its completion.
val client: LDClient = LDClient.init(this@BaseApplication, ldConfig, context, 5)
```
