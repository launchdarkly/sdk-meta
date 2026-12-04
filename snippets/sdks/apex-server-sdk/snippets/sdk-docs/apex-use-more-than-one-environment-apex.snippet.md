---
id: apex-server-sdk/sdk-docs/apex-use-more-than-one-environment-apex
sdk: apex-server-sdk
kind: reference
lang: java
description: "Apex in section \"Use more than one environment in a Salesforce org\""
validation:
  scaffold: apex-server-sdk/scaffolds/apex-syntax-only
---

```java
LDConfig config = new LDConfig.Builder()
    .setScopeKey('myproject-production')
    .build();
LDClient client = new LDClient(config);
```
