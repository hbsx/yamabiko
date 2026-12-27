# UDP port hopping

This branch extends upstream v313.05. It pins the [Tsubasa relay implementation](https://github.com/hbsx/tsubasa/commit/4d42650d6c6187756beeb7a0fc250973c4d0737b) in go.mod. Go 1.27.5 or newer can build the client from this checkout alone.

```sh
go mod download
go build -trimpath -ldflags "-X github.com/AFK-in-RL/tsubasa/version.Version=313.05-hop.wide" ./cmd/yamabiko
```

For the SOCKS/HTTP proxy with a UDP tunnel, put `yamabiko-hop.json` next to `yamabiko.toml` and restart the core. Example for an exit named `demo` on a documentation-only address:

```json
{
  "interval": "30s",
  "random": true,
  "min_distance": 5000,
  "exits": {"demo": "192.0.2.1:12000"}
}
```

Replace the example with the exit name and resolved entry address in your configuration. The server advertises the available ports. To override them, add a top-level `"ports": {"demo": [12000, 31000, 54000]}` with the entry port first. Use 2 to 64 distinct ports that the server listens on.

The minimum interval is five seconds. With active traffic the client tries to start a new session at an eligible port, and skips a tick if none meets the minimum numeric distance. The log records successful changes as `port hop OK`. Discovery and recovery operate independently. Remove the JSON file and restart to disable timed changes.

See LICENSE and NOTICE for upstream terms.
