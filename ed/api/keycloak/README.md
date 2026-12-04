Keycloak
-

[docs](https://www.keycloak.org/documentation)

Configuration for simple: service-2-service communication:
1. Create realm, provide only name.
2. Create client, enable "Client authentication", uncheck "Standard flow", check "Service account roles".
3. Edit just created client, go to tab "Advanced", enable "Use refresh tokens for client credentials grant".
