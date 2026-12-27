package relay

import (
	"context"
	"math/rand/v2"
	"slices"
	"time"
)

func chooseWide(ports []uint16, current, minGap uint16, random bool) uint16 {
	if len(ports) < 2 || len(ports) > 64 {
		return 0
	}
	start := (slices.Index(ports, current) + 1) % len(ports)
	var ok []uint16
	for i := range ports {
		p := ports[(start+i)%len(ports)]
		d := int(p) - int(current)
		if d < 0 {
			d = -d
		}
		if p != 0 && p != current && d >= int(minGap) {
			ok = append(ok, p)
		}
	}
	if len(ok) == 0 {
		return 0
	}
	if !random {
		return ok[0]
	}
	return ok[rand.IntN(len(ok))]
}
func (c *Client) wideLoop(ctx context.Context) {
	tick := time.NewTicker(c.cfg.PortHop)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			c.wideHop(ctx)
		}
	}
}
func (c *Client) wideHop(ctx context.Context) {
	c.hsMu.Lock()
	defer c.hsMu.Unlock()
	if c.shut || ctx.Err() != nil || c.cfg.on(c.overTCP.Load()).Transport == "faketcp" {
		return
	}
	c.mu.Lock()
	idx := c.serverIdx
	server := c.servers[idx]
	key := server.String()
	name := c.cfg.PortHopServers[key]
	old := c.began.Port()
	used := c.lastTX.when().After(c.lastHS) && time.Since(c.lastHS) >= 1500*time.Millisecond
	ports := c.cfg.PortHopLists[key]
	if plan := c.dial[key]; len(ports) == 0 && plan != nil {
		for _, a := range plan.places {
			if a.Addr() == placeAt(server).Addr() {
				ports = append(ports, a.Port())
			}
		}
	}
	c.mu.Unlock()
	if !used || name == "" || old == 0 {
		return
	}
	next := chooseWide(ports, old, c.cfg.MinHopDistance, c.cfg.RandomPortHop)
	if next == 0 {
		return
	}
	d := c.dialPort(idx, nil, next)
	if d.err != nil {
		c.cfg.logf("port hop failed: %v", d.err)
		return
	}
	c.install(d)
	c.mu.Lock()
	now := c.began.Port()
	c.mu.Unlock()
	if now == next && c.cfg.OnPortHop != nil {
		c.cfg.OnPortHop(name, old, now)
	}
}
