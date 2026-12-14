---
id: dotnet-client-sdk/sdk-info/init
sdk: dotnet-client-sdk
kind: init
lang: csharp
file: dotnet-client-sdk/init.txt
description: Client initialization snippet for dotnet-client-sdk.
validation:
  scaffold: dotnet-client-sdk/scaffolds/init-runner
  placeholders:
    YOUR_MOBILE_KEY: LAUNCHDARKLY_MOBILE_KEY
---

```csharp
using LaunchDarkly.Sdk;
using LaunchDarkly.Sdk.Client;

// A context is who you're evaluating flags for. 'user' is the default kind, nothing to set up.
// It's set once here. When someone signs in, call identify() with their ID.
// This runs as-is. Before you roll out, replace the key with your signed-in user's ID.
Context context = Context.New("example-user-key");

// This is your mobile key.
var timeSpan = TimeSpan.FromSeconds(5);
var client = await LdClient.InitAsync("YOUR_MOBILE_KEY", ConfigurationBuilder.AutoEnvAttributes.Enabled, context, timeSpan);

if (client.Initialized)
{
    Console.WriteLine("SDK successfully initialized!");
}
```
