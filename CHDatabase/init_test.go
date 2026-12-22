package chdatabase

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Phofuture/photon-core-starter/configuration"
)

// 連線失敗的 log 不可包含密碼。在子行程跑 Start，才抓得到 gorm / driver 自己印的訊息。
func TestStartDoesNotLogPassword(t *testing.T) {
	if os.Getenv("STARTER_LOG_CHILD") == "1" {
		configuration.InitConfiguration()
		if err := Start(context.Background()); err == nil {
			t.Fatal("expected connection failure")
		}
		return
	}

	// port 1 沒有服務，連線一定被拒。hosts 的 key 是欄位名（mapstructure 不讀 yaml tag）
	config := `
clickhouse:
  master:
    hosts: ["127.0.0.1:1"]
    auth: {database: testdb, username: tester, password: fake-master-secret}
  slave:
    hosts: ["127.0.0.1:1"]
    auth: {database: testdb, username: tester, password: fake-slave-secret}
`
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "config.yml"), []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestStartDoesNotLogPassword$")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "STARTER_LOG_CHILD=1")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("child process failed: %v\n%s", err, output)
	}

	for _, secret := range []string{"fake-master-secret", "fake-slave-secret"} {
		if strings.Contains(string(output), secret) {
			t.Errorf("log contains password %q:\n%s", secret, output)
		}
	}
	for _, want := range []string{"fail to connect master clickhouse database", "127.0.0.1:1", "testdb"} {
		if !strings.Contains(string(output), want) {
			t.Errorf("log missing %q:\n%s", want, output)
		}
	}
}
