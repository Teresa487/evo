// 后端测试的进程级设置。

package backend

import (
	"os"
	"testing"
)

// TestMain 关闭 dataDir 锁：每个测试用独立的 t.TempDir，不需要进程间互斥；
// Windows 上残留的 crush.lock 句柄会让 TempDir 清理失败。
func TestMain(m *testing.M) {
	_ = os.Setenv("EVO_SKIP_DATADIR_LOCK", "1")
	os.Exit(m.Run())
}
