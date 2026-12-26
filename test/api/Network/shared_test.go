package api_test

import (
	"context"
	"crypto/tls"
	"fmt"
	"os"
	"sync/atomic"
	"testing"

	pveSDK "github.com/Telmate/proxmox-api-go/proxmox"
	"github.com/Telmate/proxmox-api-go/test"
	api_test "github.com/Telmate/proxmox-api-go/test/api"
	"github.com/stretchr/testify/require"
)

var networkTestsRan atomic.Bool

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func newNetworkLabClient() (pveSDK.NetworkInterface, pveSDK.NodeName, error) {
	node := pveSDK.NodeName(envOrDefault("PM_NODE", test.FirstNode))
	user := envOrDefault("PM_USER", test.UserID)
	pass := envOrDefault("PM_PASS", test.Password)

	var (
		cl  *pveSDK.Client
		err error
	)
	if apiURL := os.Getenv("PM_API_URL"); apiURL != "" {
		cl, err = pveSDK.NewClient(apiURL, nil, "", &tls.Config{InsecureSkipVerify: true}, "", 1000, nil, test.FeatureFlags)
	} else {
		cl, err = api_test.NewClient()
	}
	if err != nil {
		return nil, "", err
	}
	if err = cl.Login(context.Background(), user, pass, ""); err != nil {
		return nil, "", err
	}
	return cl.New().Network, node, nil
}

func networkTestClient(t *testing.T) (pveSDK.NetworkInterface, pveSDK.NodeName) {
	t.Helper()
	networkTestsRan.Store(true)
	c, node, err := newNetworkLabClient()
	require.NoError(t, err)
	return c, node
}

func cleanupNetworkInterface(t *testing.T, c pveSDK.NetworkInterface, node pveSDK.NodeName, iface pveSDK.NetworkInterfaceID) {
	t.Helper()
	t.Cleanup(func() {
		_, _ = c.Delete(context.Background(), node, iface)
	})
}

func TestMain(m *testing.M) {
	code := m.Run()
	if networkTestsRan.Load() {
		if c, node, err := newNetworkLabClient(); err != nil {
			fmt.Fprintf(os.Stderr, "network test post-suite cleanup client init failed: %v\n", err)
			if code == 0 {
				code = 1
			}
		} else if err := c.Apply(context.Background(), node); err != nil {
			fmt.Fprintf(os.Stderr, "network test post-suite apply cleanup failed: %v\n", err)
			if code == 0 {
				code = 1
			}
		}
	}
	os.Exit(code)
}
