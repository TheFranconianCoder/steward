package wails

import (
	"testing"
	"time"

	"github.com/TheFranconianCoder/steward/internal/adapters/gateway/filesystem"
	"github.com/TheFranconianCoder/steward/internal/features/miseconfig"
	"github.com/TheFranconianCoder/steward/internal/features/portier"
)

func TestReadsDoNotWaitForLongOperations(t *testing.T) {
	miseConfig := miseconfig.New(filesystem.NewMiseConfigRepository(t.TempDir()))
	portierUseCases := portier.New(portier.Dependencies{Repository: filesystem.NewPortierRepository(t.TempDir())})
	svc := New(Dependencies{MiseConfig: miseConfig, Portier: portierUseCases})
	svc.opsMu.Lock()
	defer svc.opsMu.Unlock()

	done := make(chan struct{})
	go func() {
		_, _ = svc.ListMiseConfigs()
		_, _ = svc.GetPortierConfig()
		_, _ = svc.ListPortierApps()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("read endpoints blocked behind long update operations")
	}
}
