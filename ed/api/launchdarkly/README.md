LaunchDarkly
-

````sh
t=''
a="Authorization: $t"

curl -H $a "https://app.launchdarkly.com/api/v2/tokens?showAll=true"

p=default
curl -H $a "https://app.launchdarkly.com/api/v2/projects/$p/environments"
````
