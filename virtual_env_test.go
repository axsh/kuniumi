package kuniumi

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// setupTestVEnv creates a VirtualEnvironment with a single mount point
// for testing. The mount maps a temporary host directory to "/workspace".
// Returns the VirtualEnvironment and the host directory path.
func setupTestVEnv(t *testing.T) (*VirtualEnvironment, string) {
	t.Helper()
	hostDir := t.TempDir()
	env := NewVirtualEnvironment(nil, map[string]string{hostDir: "/workspace"})
	return env, hostDir
}

// setupMultiMountVEnv creates a VirtualEnvironment with two separate mount
// points for testing cross-mount scenarios. Mounts:
//   - hostDir1 -> /mount1
//   - hostDir2 -> /mount2
//
// Returns the VirtualEnvironment and both host directory paths.
func setupMultiMountVEnv(t *testing.T) (*VirtualEnvironment, string, string) {
	t.Helper()
	hostDir1 := t.TempDir()
	hostDir2 := t.TempDir()
	env := NewVirtualEnvironment(nil, map[string]string{
		hostDir1: "/mount1",
		hostDir2: "/mount2",
	})
	return env, hostDir1, hostDir2
}

// --- R1: ResolvePath ---

func TestResolvePath_Mounted(t *testing.T) {
	env, hostDir := setupTestVEnv(t)

	result, err := env.ResolvePath("/workspace/data")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := filepath.Join(hostDir, "data")
	if result != expected {
		t.Errorf("ResolvePath returned %q, want %q", result, expected)
	}
}

func TestResolvePath_NotMounted(t *testing.T) {
	env, _ := setupTestVEnv(t)

	_, err := env.ResolvePath("/unmounted/path")
	if err == nil {
		t.Fatal("expected error for unmounted path, got nil")
	}
	if !strings.Contains(err.Error(), "path not mounted") {
		t.Errorf("error should contain 'path not mounted', got: %v", err)
	}
}

func TestResolvePath_RelativePath(t *testing.T) {
	env, hostDir := setupTestVEnv(t)

	// Create subdirectory on host for CWD change
	subdir := filepath.Join(hostDir, "subdir")
	if err := os.MkdirAll(subdir, 0755); err != nil {
		t.Fatalf("failed to create subdir: %v", err)
	}
	if err := env.ChangeCurrentDirectory("/workspace/subdir"); err != nil {
		t.Fatalf("failed to change directory: %v", err)
	}

	result, err := env.ResolvePath("file.txt")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := filepath.Join(hostDir, "subdir", "file.txt")
	if result != expected {
		t.Errorf("ResolvePath returned %q, want %q", result, expected)
	}
}

// --- R2: MkdirAll ---

func TestMkdirAll_CreateNested(t *testing.T) {
	env, hostDir := setupTestVEnv(t)

	err := env.MkdirAll("/workspace/a/b/c", 0755)
	if err != nil {
		t.Fatalf("MkdirAll failed: %v", err)
	}

	// Verify on host filesystem
	info, err := os.Stat(filepath.Join(hostDir, "a", "b", "c"))
	if err != nil {
		t.Fatalf("directory not created on host: %v", err)
	}
	if !info.IsDir() {
		t.Error("expected directory, got file")
	}
}

func TestMkdirAll_AlreadyExists(t *testing.T) {
	env, hostDir := setupTestVEnv(t)

	// Pre-create the directory on host
	if err := os.MkdirAll(filepath.Join(hostDir, "existing"), 0755); err != nil {
		t.Fatalf("setup failed: %v", err)
	}

	// Should not error (idempotent)
	err := env.MkdirAll("/workspace/existing", 0755)
	if err != nil {
		t.Fatalf("MkdirAll on existing dir should not error: %v", err)
	}
}

func TestMkdirAll_NotMounted(t *testing.T) {
	env, _ := setupTestVEnv(t)

	err := env.MkdirAll("/unmounted/dir", 0755)
	if err == nil {
		t.Fatal("expected error for unmounted path, got nil")
	}
}

// --- R3: Stat ---

func TestStat_File(t *testing.T) {
	env, hostDir := setupTestVEnv(t)

	// Create a file on host
	content := []byte("hello")
	if err := os.WriteFile(filepath.Join(hostDir, "test.txt"), content, 0644); err != nil {
		t.Fatalf("setup failed: %v", err)
	}

	info, err := env.Stat("/workspace/test.txt")
	if err != nil {
		t.Fatalf("Stat failed: %v", err)
	}
	if info.Size() != int64(len(content)) {
		t.Errorf("size = %d, want %d", info.Size(), len(content))
	}
	if info.IsDir() {
		t.Error("expected file, got directory")
	}
}

func TestStat_Directory(t *testing.T) {
	env, hostDir := setupTestVEnv(t)

	if err := os.MkdirAll(filepath.Join(hostDir, "subdir"), 0755); err != nil {
		t.Fatalf("setup failed: %v", err)
	}

	info, err := env.Stat("/workspace/subdir")
	if err != nil {
		t.Fatalf("Stat failed: %v", err)
	}
	if !info.IsDir() {
		t.Error("expected directory, got file")
	}
}

func TestStat_NotFound(t *testing.T) {
	env, _ := setupTestVEnv(t)

	_, err := env.Stat("/workspace/nonexistent")
	if err == nil {
		t.Fatal("expected error for nonexistent path, got nil")
	}
	if !os.IsNotExist(err) {
		t.Errorf("expected os.IsNotExist error, got: %v", err)
	}
}

// --- R4: Exists ---

func TestExists_FileExists(t *testing.T) {
	env, hostDir := setupTestVEnv(t)

	if err := os.WriteFile(filepath.Join(hostDir, "test.txt"), []byte("data"), 0644); err != nil {
		t.Fatalf("setup failed: %v", err)
	}

	exists, err := env.Exists("/workspace/test.txt")
	if err != nil {
		t.Fatalf("Exists failed: %v", err)
	}
	if !exists {
		t.Error("expected file to exist")
	}
}

func TestExists_FileNotFound(t *testing.T) {
	env, _ := setupTestVEnv(t)

	exists, err := env.Exists("/workspace/nonexistent")
	if err != nil {
		t.Fatalf("Exists should not error for missing file: %v", err)
	}
	if exists {
		t.Error("expected file to not exist")
	}
}

func TestExists_NotMounted(t *testing.T) {
	env, _ := setupTestVEnv(t)

	exists, err := env.Exists("/unmounted/path")
	if err == nil {
		t.Fatal("expected error for unmounted path, got nil")
	}
	if exists {
		t.Error("exists should be false for unmounted path")
	}
}

// --- R5: Rename ---

func TestRename_File(t *testing.T) {
	env, _ := setupTestVEnv(t)

	content := []byte("content")
	if err := env.WriteFile("/workspace/old.txt", content); err != nil {
		t.Fatalf("setup WriteFile failed: %v", err)
	}

	err := env.Rename("/workspace/old.txt", "/workspace/new.txt")
	if err != nil {
		t.Fatalf("Rename failed: %v", err)
	}

	// Old path should not exist
	exists, _ := env.Exists("/workspace/old.txt")
	if exists {
		t.Error("old file should not exist after rename")
	}

	// New path should exist with same content
	data, err := env.ReadFile("/workspace/new.txt", 0, int64(len(content)))
	if err != nil {
		t.Fatalf("ReadFile on new path failed: %v", err)
	}
	if string(data) != string(content) {
		t.Errorf("content = %q, want %q", string(data), string(content))
	}
}

func TestRename_CrossMount(t *testing.T) {
	env, _, hostDir2 := setupMultiMountVEnv(t)
	_ = hostDir2

	// Create a file in mount1
	if err := env.WriteFile("/mount1/file.txt", []byte("data")); err != nil {
		t.Fatalf("setup WriteFile failed: %v", err)
	}

	// Attempt cross-mount rename
	err := env.Rename("/mount1/file.txt", "/mount2/file.txt")
	if err == nil {
		t.Fatal("expected error for cross-mount rename, got nil")
	}
	if !strings.Contains(err.Error(), "cross-mount") {
		t.Errorf("error should contain 'cross-mount', got: %v", err)
	}
}

// --- R6: RemoveAll ---

func TestRemoveAll_Directory(t *testing.T) {
	env, _ := setupTestVEnv(t)

	// Create nested structure
	if err := env.MkdirAll("/workspace/dir/sub", 0755); err != nil {
		t.Fatalf("MkdirAll failed: %v", err)
	}
	if err := env.WriteFile("/workspace/dir/sub/f.txt", []byte("data")); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	// Remove recursively
	err := env.RemoveAll("/workspace/dir")
	if err != nil {
		t.Fatalf("RemoveAll failed: %v", err)
	}

	exists, _ := env.Exists("/workspace/dir")
	if exists {
		t.Error("directory should not exist after RemoveAll")
	}
}

func TestRemoveAll_MountPointGuard(t *testing.T) {
	env, _ := setupTestVEnv(t)

	err := env.RemoveAll("/workspace")
	if err == nil {
		t.Fatal("expected error when removing mount point root, got nil")
	}
	if !strings.Contains(err.Error(), "cannot remove mount point root") {
		t.Errorf("error should contain 'cannot remove mount point root', got: %v", err)
	}
}

// --- R7: AppendFile ---

func TestAppendFile_Existing(t *testing.T) {
	env, _ := setupTestVEnv(t)

	// Create initial file
	if err := env.WriteFile("/workspace/log.txt", []byte("hello")); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	// Append to it
	err := env.AppendFile("/workspace/log.txt", []byte(" world"))
	if err != nil {
		t.Fatalf("AppendFile failed: %v", err)
	}

	// Verify combined content
	data, err := env.ReadFile("/workspace/log.txt", 0, 1024)
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	if string(data) != "hello world" {
		t.Errorf("content = %q, want %q", string(data), "hello world")
	}
}

func TestAppendFile_NewFile(t *testing.T) {
	env, _ := setupTestVEnv(t)

	err := env.AppendFile("/workspace/new.txt", []byte("data"))
	if err != nil {
		t.Fatalf("AppendFile to new file failed: %v", err)
	}

	data, err := env.ReadFile("/workspace/new.txt", 0, 1024)
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	if string(data) != "data" {
		t.Errorf("content = %q, want %q", string(data), "data")
	}
}

// --- R8: MkdirTemp ---

func TestMkdirTemp_Create(t *testing.T) {
	env, _ := setupTestVEnv(t)

	path, err := env.MkdirTemp("/workspace", "tmp-*")
	if err != nil {
		t.Fatalf("MkdirTemp failed: %v", err)
	}
	if !strings.HasPrefix(path, "/workspace/tmp-") {
		t.Errorf("path %q should have prefix /workspace/tmp-", path)
	}

	// Verify it exists
	exists, err := env.Exists(path)
	if err != nil {
		t.Fatalf("Exists failed: %v", err)
	}
	if !exists {
		t.Error("temp directory should exist")
	}
}

func TestMkdirTemp_Pattern(t *testing.T) {
	env, _ := setupTestVEnv(t)

	path, err := env.MkdirTemp("/workspace", "prefix-*-suffix")
	if err != nil {
		t.Fatalf("MkdirTemp failed: %v", err)
	}

	baseName := filepath.Base(path)
	if !strings.HasPrefix(baseName, "prefix-") {
		t.Errorf("baseName %q should have prefix 'prefix-'", baseName)
	}
	if !strings.HasSuffix(baseName, "-suffix") {
		t.Errorf("baseName %q should have suffix '-suffix'", baseName)
	}
}

func TestMkdirTemp_NotMounted(t *testing.T) {
	env, _ := setupTestVEnv(t)

	_, err := env.MkdirTemp("/unmounted", "tmp-*")
	if err == nil {
		t.Fatal("expected error for unmounted path, got nil")
	}
}

func TestMkdirTemp_ReturnsVirtualPath(t *testing.T) {
	env, _ := setupTestVEnv(t)

	path, err := env.MkdirTemp("/workspace", "test-*")
	if err != nil {
		t.Fatalf("MkdirTemp failed: %v", err)
	}

	// Must be a virtual path (starts with /)
	if !strings.HasPrefix(path, "/") {
		t.Errorf("path %q should be a virtual path starting with /", path)
	}

	// Must be usable with other VirtualEnvironment methods
	exists, err := env.Exists(path)
	if err != nil {
		t.Fatalf("Exists on returned path failed: %v", err)
	}
	if !exists {
		t.Error("returned virtual path should exist")
	}
}

// --- R9: CreateTemp ---

func TestCreateTemp_Create(t *testing.T) {
	env, _ := setupTestVEnv(t)

	path, err := env.CreateTemp("/workspace", "log-*.txt")
	if err != nil {
		t.Fatalf("CreateTemp failed: %v", err)
	}
	if !strings.HasPrefix(path, "/workspace/log-") {
		t.Errorf("path %q should have prefix /workspace/log-", path)
	}
	if !strings.HasSuffix(path, ".txt") {
		t.Errorf("path %q should have suffix .txt", path)
	}
}

func TestCreateTemp_Pattern(t *testing.T) {
	env, _ := setupTestVEnv(t)

	path, err := env.CreateTemp("/workspace", "data-*")
	if err != nil {
		t.Fatalf("CreateTemp failed: %v", err)
	}
	if !strings.HasPrefix(path, "/workspace/data-") {
		t.Errorf("path %q should have prefix /workspace/data-", path)
	}
}

func TestCreateTemp_NotMounted(t *testing.T) {
	env, _ := setupTestVEnv(t)

	_, err := env.CreateTemp("/unmounted", "tmp-*")
	if err == nil {
		t.Fatal("expected error for unmounted path, got nil")
	}
}

func TestCreateTemp_ReturnsVirtualPath(t *testing.T) {
	env, _ := setupTestVEnv(t)

	path, err := env.CreateTemp("/workspace", "test-*")
	if err != nil {
		t.Fatalf("CreateTemp failed: %v", err)
	}

	// Must be a virtual path (starts with /)
	if !strings.HasPrefix(path, "/") {
		t.Errorf("path %q should be a virtual path starting with /", path)
	}

	// Must be usable with other VirtualEnvironment methods
	exists, err := env.Exists(path)
	if err != nil {
		t.Fatalf("Exists on returned path failed: %v", err)
	}
	if !exists {
		t.Error("returned virtual path should exist")
	}
}
