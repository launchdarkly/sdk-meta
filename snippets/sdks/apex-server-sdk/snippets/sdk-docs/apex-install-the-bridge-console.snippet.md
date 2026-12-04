---
id: apex-server-sdk/sdk-docs/apex-install-the-bridge-console
sdk: apex-server-sdk
kind: reference
lang: bash
description: "Console in section \"Install the bridge\""
---

```bash
cd bridge && go build .

export LD_SDK_KEY='an active LaunchDarkly SDK key'
export SALESFORCE_URL='https://MyDomainName.my.salesforce.com/services/apexrest/'
export OAUTH_GRANT_TYPE='client-credentials'
export OAUTH_ID='Your Salesforce OAuth consumer key'
export OAUTH_SECRET='Your Salesforce OAuth consumer secret'

./bridge
```
