#Posthog Proxy Go

This is a basic setup that works for proxying posthog traffic for session replays and analytics. 

It is using http so you must handle your https logic yourself. Use the env vars PORT to set the port and point your traffic to that localhost address like PORT=6055 and localhost:6055 for instance.

## Logging

Use env var LOGGING=true if you want to add logs to debug or track requests. (if you have a caching layer it won't catch all requests though, remember that)

- [carsho.dev](https://carsho.dev)
- [carsonshort.com](https://carsonshort.com)
- [casholab.com](https://casholab.com) 
