package relay

import (
	"fmt"
	"slices"
	"testing"
)

func TestWide(t *testing.T) {
	for _, host := range []string{"0.0.0.0:", "[::1]:"} {
		s := host + "10000"
		for i := 1; i < 64; i++ {
			s += fmt.Sprintf(",%d", 10000+875*i)
		}
		if len(PortsAt(s)) != 64 {
			t.Fatal("discrete ports")
		}
		if err := CanListen(s); err != nil {
			t.Fatal(err)
		}
		if CanListen(s+",10100") == nil || CanListen(host+"30000,30000") == nil {
			t.Fatal("bad list")
		}
	}
	for _, s := range []string{"0,1", "1,1", "42,65536", "32,"} {
		if _, err := discretePorts(s); err == nil {
			t.Fatal(s)
		}
	}
	ports := make([]uint16, 64)
	for i := range ports {
		ports[i] = uint16(10000 + i*875)
	}
	for _, p := range ports {
		seen := map[uint16]bool{}
		for range 500 {
			n := chooseWide(ports, p, 5000, true)
			d := int(n) - int(p)
			if !slices.Contains(ports, n) || (d < 5000 && d > -5000) {
				t.Fatal(p, n)
			}
			seen[n] = true
		}
		if len(seen) < 2 {
			t.Fatal(p)
		}
	}
	if chooseWide([]uint16{10000, 14999}, 10000, 5000, true) != 0 || chooseWide([]uint16{10000, 15000}, 15000, 5000, true) != 10000 {
		t.Fatal("boundary")
	}
}
