# UDP port hopping

This branch extends upstream v313.05. Use Go 1.27.5 or newer.

```sh
go test ./relay -run TestWide
go build -trimpath -ldflags "-X github.com/AFK-in-RL/tsubasa/version.Version=313.05-hop.wide" ./cmd/tsubasa-tun
```

The UDP listener accepts a comma-separated list of up to 64 distinct ports, for example `-listen 0.0.0.0:12000,31000,54000`. Keep the original entry port first. Allow each listed UDP port through the host firewall and provider network rules. Verify the configuration with `-check` before restarting.

The server advertises its listening ports. The [Yamabiko port-hop client](https://github.com/hbsx/yamabiko/tree/port-hop) can move an active session to an eligible port at a configurable interval. Minimum distance applies to timed session changes only. Discovery, recovery and path selection are independent.

See LICENSE and NOTICE for the upstream terms.
