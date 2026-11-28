package main

import (
	"net/netip"
	"os"
	"testing"
)

// TestMain keeps teardown tests off the host's routing table.
func TestMain(m *testing.M) {
	waitRouteGone = func(netip.Prefix) {}
	os.Exit(m.Run())
}
