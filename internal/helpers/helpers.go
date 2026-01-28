package helpers

import (
	"fmt"
	"os"
	"path/filepath"
)

func SocketPath(app string) string {
	if dir := os.Getenv("XDG_RUNTIME_DIR"); dir != "" {
		return filepath.Join(dir, fmt.Sprintf("%s.sock", app))
	}

	uid := os.Getuid()
	p := fmt.Sprintf("/run/user/%d", uid)
	if st, err := os.Stat(p); err == nil && st.IsDir() {
		return filepath.Join(p, fmt.Sprintf("%s.sock", app))
	}

	if cache, err := os.UserCacheDir(); err == nil {
		return filepath.Join(cache, app, fmt.Sprintf("%s.sock", app))
	}

	return fmt.Sprintf("/tmp/%s-%d.sock", app, uid)
}
