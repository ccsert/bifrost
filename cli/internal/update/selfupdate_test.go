package update

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/maximhq/bifrost/cli/internal/config"
)

func setTestHome(t *testing.T, home string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Setenv("USERPROFILE", home)
		return
	}
	t.Setenv("HOME", home)
}

func TestResolveManagedBinaryTargetFallsBackToCLIInstallLocation(t *testing.T) {
	home := t.TempDir()
	setTestHome(t, home)

	binaryName := "bifrost"
	if runtime.GOOS == "windows" {
		binaryName = "bifrost.exe"
	}

	got, err := bifrostCLIManagedBinaryPath(binaryName)
	if err != nil {
		t.Fatalf("bifrostCLIManagedBinaryPath() error = %v", err)
	}

	want := filepath.Join(home, ".bifrost", "bin", binaryName)
	if got != want {
		t.Fatalf("bifrostCLIManagedBinaryPath() = %q, want %q", got, want)
	}
}

func TestIsWrapperManagedBinaryPathMatchesCLIInstallLocation(t *testing.T) {
	home := t.TempDir()
	setTestHome(t, home)

	binaryName := "bifrost"
	if runtime.GOOS == "windows" {
		binaryName = "bifrost.exe"
	}

	path := filepath.Join(home, ".bifrost", "bin", binaryName)
	if !isWrapperManagedBinaryPath(path, binaryName) {
		t.Fatalf("expected %q to be recognized as wrapper-managed", path)
	}
}

func TestIsWrapperManagedBinaryPathMatchesCacheInstallLocation(t *testing.T) {
	if runtime.GOOS == "windows" {
		localAppData := t.TempDir()
		t.Setenv("LOCALAPPDATA", localAppData)
		path := filepath.Join(localAppData, "bifrost", "v1.2.3", "bin", "bifrost.exe-0")
		if !isWrapperManagedBinaryPath(path, "bifrost.exe") {
			t.Fatalf("expected %q to be recognized as wrapper-managed cache path", path)
		}
		return
	}

	home := t.TempDir()
	setTestHome(t, home)
	if runtime.GOOS == "linux" {
		xdg := filepath.Join(home, ".custom-cache")
		t.Setenv("XDG_CACHE_HOME", xdg)
		path := filepath.Join(xdg, "bifrost", "v1.2.3", "bin", "bifrost-0")
		if !isWrapperManagedBinaryPath(path, "bifrost") {
			t.Fatalf("expected %q to be recognized as wrapper-managed cache path", path)
		}
		return
	}

	path := filepath.Join(home, "Library", "Caches", "bifrost", "v1.2.3", "bin", "bifrost-0")
	if !isWrapperManagedBinaryPath(path, "bifrost") {
		t.Fatalf("expected %q to be recognized as wrapper-managed cache path", path)
	}
}

func TestStageUpdateBinaryCopiesIntoTargetDirectory(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	targetDir := filepath.Join(root, ".bifrost", "bin")
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		t.Fatalf("mkdir target dir: %v", err)
	}

	downloadPath := filepath.Join(t.TempDir(), "downloaded-bifrost")
	if err := os.WriteFile(downloadPath, []byte("new-binary"), 0o600); err != nil {
		t.Fatalf("write download: %v", err)
	}

	targetPath := filepath.Join(targetDir, "bifrost")
	stagePath, err := stageUpdateBinary(downloadPath, targetPath, 0o755)
	if err != nil {
		t.Fatalf("stageUpdateBinary() error = %v", err)
	}

	if filepath.Dir(stagePath) != targetDir {
		t.Fatalf("stage path dir = %q, want %q", filepath.Dir(stagePath), targetDir)
	}
	if got, err := os.ReadFile(stagePath); err != nil {
		t.Fatalf("read staged file: %v", err)
	} else if string(got) != "new-binary" {
		t.Fatalf("staged file contents = %q, want %q", string(got), "new-binary")
	}
}

func TestUpdateCheckCanBeDisabled(t *testing.T) {
	statePath := filepath.Join(t.TempDir(), "state.json")
	if err := config.SaveState(statePath, &config.State{
		LastVersionCheck: time.Now().Unix(),
		LastKnownVersion: "v2.0.0",
	}); err != nil {
		t.Fatal(err)
	}

	for _, flag := range []string{"BIFROST_OFFLINE_MODE", "BIFROST_DISABLE_UPDATE_CHECK", "BIFROST_NO_UPDATE_CHECK"} {
		t.Setenv(flag, "")
		t.Run(flag, func(t *testing.T) {
			t.Setenv(flag, "1")
			if result := <-CheckInBackground("v1.0.0", statePath); result != nil {
				t.Errorf("update check returned a result with %s enabled", flag)
			}
		})
	}
	if result := <-CheckInBackground("v1.0.0", statePath); result == nil || !result.UpdateAvailable {
		t.Error("update check did not return the cached newer version with the switches unset")
	}
}

func TestOfflineSelfUpdateReturnsBeforeFetching(t *testing.T) {
	t.Setenv("BIFROST_OFFLINE_MODE", "true")
	if err := RunSelfUpdate("v1.0.0"); err == nil || err.Error() != "self-update is disabled in offline mode" {
		t.Fatalf("expected offline error, got %v", err)
	}
}
