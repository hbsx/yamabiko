package yamabiko

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/AFK-in-RL/tsubasa/relay"
	"io"
	"log"
	"net"
	"os"
	"path/filepath"
	"time"
)

func configureHop(cfg *relay.Config, path string, addrs []*net.UDPAddr, names []string) error {
	if path == "" {
		return nil
	}
	data, err := os.ReadFile(filepath.Join(filepath.Dir(path), "yamabiko-hop.json"))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	var h struct {
		Exit, Server, Interval string
		Exits                  map[string]string
		Ports                  map[string][]uint16
		Random                 bool
		MinDistance            uint16 `json:"min_distance"`
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&h); err != nil {
		return fmt.Errorf("yamabiko-hop.json: %w", err)
	}
	if dec.Decode(new(any)) != io.EOF {
		return fmt.Errorf("yamabiko-hop.json: unexpected trailing data")
	}
	interval, err := time.ParseDuration(h.Interval)
	if h.Exits == nil && h.Exit != "" && h.Server != "" {
		h.Exits = map[string]string{h.Exit: h.Server}
	}
	if err != nil || interval < 5*time.Second || len(h.Exits) == 0 {
		return fmt.Errorf("yamabiko-hop.json: require exit, server and interval >= 5s")
	}
	cfg.PortHopServers = make(map[string]string)
	cfg.RandomPortHop = h.Random
	cfg.MinHopDistance = h.MinDistance
	if h.Random {
		log.Printf("yamabiko: random port hopping enabled, minimum distance %d", h.MinDistance)
	}
	cfg.PortHopLists = make(map[string][]uint16)
	for i, a := range addrs {
		if i < len(names) && a.String() == h.Exits[names[i]] {
			if ports, ok := h.Ports[names[i]]; ok {
				if len(ports) < 2 || len(ports) > 64 || int(ports[0]) != a.Port {
					return fmt.Errorf("invalid port list for %s", names[i])
				}
				seen := map[uint16]bool{}
				for _, p := range ports {
					if p == 0 || seen[p] {
						return fmt.Errorf("invalid or duplicate port for %s", names[i])
					}
					seen[p] = true
				}
				cfg.PortHopLists[a.String()] = ports
				log.Printf("yamabiko: %s UDP ports %v", names[i], ports)
			}
			cfg.PortHopServers[a.String()] = names[i]
			cfg.PortHop = interval
			cfg.OnPortHop = func(name string, old, next uint16) { log.Printf("yamabiko: %s port hop OK %d -> %d", name, old, next) }
			log.Printf("yamabiko: port hopping configured for %s every %s on active traffic", names[i], interval)
		}
	}
	if len(cfg.PortHopServers) > 0 {
		return nil
	}
	log.Printf("yamabiko: port hopping disabled: no matching exit")
	return nil
}
