# 000-VirtualEnv-FileOps-Enhancement

> **Source Specification**: `prompts/phases/000-firstrelease/ideas/feat-virtual-env-enhancement/000-VirtualEnv-FileOps-Enhancement.md`

## Goal Description

`VirtualEnvironment` の `resolvePath` メソッドを `ResolvePath` として公開し、不足しているファイルシステム操作メソッド9つ（`MkdirAll`, `Stat`, `Exists`, `Rename`, `RemoveAll`, `AppendFile`, `MkdirTemp`, `CreateTemp`）を追加する。全メソッドに充実した godoc コメントを付与する。

## User Review Required

None.

## Requirement Traceability

| Requirement (from Spec) | Implementation Point (Section/File) |
| :--- | :--- |
| R1: `ResolvePath` の公開 | Proposed Changes > `virtual_env.go` — resolvePath → ResolvePath リネーム |
| R2: `MkdirAll` | Proposed Changes > `virtual_env.go` — MkdirAll 追加 |
| R3: `Stat` | Proposed Changes > `virtual_env.go` — Stat 追加 |
| R4: `Exists` | Proposed Changes > `virtual_env.go` — Exists 追加 |
| R5: `Rename` | Proposed Changes > `virtual_env.go` — Rename 追加 |
| R6: `RemoveAll` | Proposed Changes > `virtual_env.go` — RemoveAll 追加 |
| R7: `AppendFile` | Proposed Changes > `virtual_env.go` — AppendFile 追加 |
| R8: `MkdirTemp` | Proposed Changes > `virtual_env.go` — MkdirTemp 追加 |
| R9: `CreateTemp` | Proposed Changes > `virtual_env.go` — CreateTemp 追加 |
| O1: `WriteFile` godoc 更新 | Proposed Changes > `virtual_env.go` — WriteFile コメント更新 |
| C1: godoc コメント充実 | 全新規メソッドの godoc コメント（全 Proposed Changes に横断） |

## Proposed Changes

### Kuniumi Core Package

#### [NEW] [virtual_env_test.go](file:///c:/Users/yam/myprog/kuniumi/virtual_env_test.go)
*   **Description**: `VirtualEnvironment` の全新規メソッドおよび `ResolvePath` 公開に対する単体テスト。TDD に基づき実装前に作成する。
*   **Technical Design**:
    *   パッケージ: `package kuniumi`
    *   テスト用ヘルパー関数 `setupTestVEnv(t *testing.T) (*VirtualEnvironment, string)`:
        *   `t.TempDir()` でホスト上の一時ディレクトリを作成
        *   `NewVirtualEnvironment(nil, map[string]string{hostDir: "/workspace"})` でマウント済み VirtualEnvironment を返す
    *   マルチマウント用ヘルパー `setupMultiMountVEnv(t *testing.T) (*VirtualEnvironment, string, string)`:
        *   2つの `t.TempDir()` で別々のホストディレクトリを作成
        *   `NewVirtualEnvironment(nil, map[string]string{hostDir1: "/mount1", hostDir2: "/mount2"})` で返す
*   **Test Cases**:

    ```go
    // --- R1: ResolvePath ---
    func TestResolvePath_Mounted(t *testing.T)
    // Setup: setupTestVEnv
    // Action: env.ResolvePath("/workspace/data")
    // Assert: result == filepath.Join(hostDir, "data"), err == nil

    func TestResolvePath_NotMounted(t *testing.T)
    // Setup: setupTestVEnv
    // Action: env.ResolvePath("/unmounted/path")
    // Assert: err != nil, contains "path not mounted"

    func TestResolvePath_RelativePath(t *testing.T)
    // Setup: setupTestVEnv, create hostDir/subdir, env.ChangeCurrentDirectory("/workspace/subdir")
    // Action: env.ResolvePath("file.txt")
    // Assert: result == filepath.Join(hostDir, "subdir", "file.txt")

    // --- R2: MkdirAll ---
    func TestMkdirAll_CreateNested(t *testing.T)
    // Setup: setupTestVEnv
    // Action: env.MkdirAll("/workspace/a/b/c", 0755)
    // Assert: err == nil, os.Stat(filepath.Join(hostDir, "a/b/c")) succeeds and IsDir

    func TestMkdirAll_AlreadyExists(t *testing.T)
    // Setup: setupTestVEnv, os.MkdirAll(filepath.Join(hostDir, "existing"), 0755)
    // Action: env.MkdirAll("/workspace/existing", 0755)
    // Assert: err == nil (idempotent)

    func TestMkdirAll_NotMounted(t *testing.T)
    // Setup: setupTestVEnv
    // Action: env.MkdirAll("/unmounted/dir", 0755)
    // Assert: err != nil

    // --- R3: Stat ---
    func TestStat_File(t *testing.T)
    // Setup: setupTestVEnv, os.WriteFile(filepath.Join(hostDir, "test.txt"), []byte("hello"), 0644)
    // Action: info, err := env.Stat("/workspace/test.txt")
    // Assert: err == nil, info.Size() == 5, info.IsDir() == false

    func TestStat_Directory(t *testing.T)
    // Setup: setupTestVEnv, os.MkdirAll(filepath.Join(hostDir, "subdir"), 0755)
    // Action: info, err := env.Stat("/workspace/subdir")
    // Assert: err == nil, info.IsDir() == true

    func TestStat_NotFound(t *testing.T)
    // Setup: setupTestVEnv
    // Action: _, err := env.Stat("/workspace/nonexistent")
    // Assert: err != nil, os.IsNotExist(err) == true

    // --- R4: Exists ---
    func TestExists_FileExists(t *testing.T)
    // Setup: setupTestVEnv, create file
    // Action: exists, err := env.Exists("/workspace/test.txt")
    // Assert: exists == true, err == nil

    func TestExists_FileNotFound(t *testing.T)
    // Setup: setupTestVEnv
    // Action: exists, err := env.Exists("/workspace/nonexistent")
    // Assert: exists == false, err == nil

    func TestExists_NotMounted(t *testing.T)
    // Setup: setupTestVEnv
    // Action: exists, err := env.Exists("/unmounted/path")
    // Assert: exists == false, err != nil

    // --- R5: Rename ---
    func TestRename_File(t *testing.T)
    // Setup: setupTestVEnv, env.WriteFile("/workspace/old.txt", []byte("content"))
    // Action: env.Rename("/workspace/old.txt", "/workspace/new.txt")
    // Assert: err == nil, Exists("/workspace/old.txt") == false, ReadFile "/workspace/new.txt" == "content"

    func TestRename_CrossMount(t *testing.T)
    // Setup: setupMultiMountVEnv, create file in /mount1
    // Action: env.Rename("/mount1/file.txt", "/mount2/file.txt")
    // Assert: err != nil, contains "cross-mount"

    // --- R6: RemoveAll ---
    func TestRemoveAll_Directory(t *testing.T)
    // Setup: setupTestVEnv, env.MkdirAll("/workspace/dir/sub", 0755), env.WriteFile("/workspace/dir/sub/f.txt", data)
    // Action: env.RemoveAll("/workspace/dir")
    // Assert: err == nil, Exists("/workspace/dir") == false

    func TestRemoveAll_MountPointGuard(t *testing.T)
    // Setup: setupTestVEnv
    // Action: env.RemoveAll("/workspace")
    // Assert: err != nil, contains "cannot remove mount point root"

    // --- R7: AppendFile ---
    func TestAppendFile_Existing(t *testing.T)
    // Setup: setupTestVEnv, env.WriteFile("/workspace/log.txt", []byte("hello"))
    // Action: env.AppendFile("/workspace/log.txt", []byte(" world"))
    // Assert: ReadFile returns "hello world"

    func TestAppendFile_NewFile(t *testing.T)
    // Setup: setupTestVEnv
    // Action: env.AppendFile("/workspace/new.txt", []byte("data"))
    // Assert: err == nil, ReadFile returns "data"

    // --- R8: MkdirTemp ---
    func TestMkdirTemp_Create(t *testing.T)
    // Setup: setupTestVEnv
    // Action: path, err := env.MkdirTemp("/workspace", "tmp-*")
    // Assert: err == nil, strings.HasPrefix(path, "/workspace/tmp-")

    func TestMkdirTemp_Pattern(t *testing.T)
    // Setup: setupTestVEnv
    // Action: path, _ := env.MkdirTemp("/workspace", "prefix-*-suffix")
    // Assert: strings.HasPrefix(path, "/workspace/prefix-"), strings.HasSuffix(path, "-suffix")

    func TestMkdirTemp_NotMounted(t *testing.T)
    // Setup: setupTestVEnv
    // Action: _, err := env.MkdirTemp("/unmounted", "tmp-*")
    // Assert: err != nil

    func TestMkdirTemp_ReturnsVirtualPath(t *testing.T)
    // Setup: setupTestVEnv
    // Action: path, _ := env.MkdirTemp("/workspace", "test-*")
    // Assert: strings.HasPrefix(path, "/"), env.Exists(path) == true

    // --- R9: CreateTemp ---
    func TestCreateTemp_Create(t *testing.T)
    // Setup: setupTestVEnv
    // Action: path, err := env.CreateTemp("/workspace", "log-*.txt")
    // Assert: err == nil, strings.HasPrefix(path, "/workspace/log-"), strings.HasSuffix(path, ".txt")

    func TestCreateTemp_Pattern(t *testing.T)
    // Setup: setupTestVEnv
    // Action: path, _ := env.CreateTemp("/workspace", "data-*")
    // Assert: strings.HasPrefix(path, "/workspace/data-")

    func TestCreateTemp_NotMounted(t *testing.T)
    // Setup: setupTestVEnv
    // Action: _, err := env.CreateTemp("/unmounted", "tmp-*")
    // Assert: err != nil

    func TestCreateTemp_ReturnsVirtualPath(t *testing.T)
    // Setup: setupTestVEnv
    // Action: path, _ := env.CreateTemp("/workspace", "test-*")
    // Assert: strings.HasPrefix(path, "/"), env.Exists(path) == true
    ```

---

#### [MODIFY] [virtual_env.go](file:///c:/Users/yam/myprog/kuniumi/virtual_env.go)
*   **Description**: `resolvePath` を `ResolvePath` にリネームし、9つの新規メソッドを追加する。全メソッドに充実した godoc コメントを付与する。

##### R1: `resolvePath` → `ResolvePath` リネーム

*   **Technical Design**: メソッド名を `resolvePath` → `ResolvePath` に変更。シグネチャは維持。
*   **Logic**:
    1. Line 94: `func (v *VirtualEnvironment) resolvePath(...)` → `func (v *VirtualEnvironment) ResolvePath(...)`
    2. 全11箇所の内部呼び出し `v.resolvePath(...)` → `v.ResolvePath(...)` に更新
    3. godoc コメントを公開メソッドとして更新:
    ```go
    // ResolvePath converts a virtual path to a real host path.
    // It ensures the path is within the mounted directories, preventing access
    // outside the sandboxed areas.
    //
    // This method is exported to allow framework users to perform custom file
    // operations using the resolved host path, while maintaining the security
    // guarantees of the mount-based sandboxing.
    //
    // Arguments:
    //   - virtualPath: The virtual path to resolve. Can be absolute (starting with "/")
    //     or relative to the current working directory.
    //
    // Returns the resolved host filesystem path, or an error if the path is not
    // within any mounted directory.
    //
    // Security: This method guarantees that the returned path is always within
    // a mounted directory. Path traversal attacks (e.g. "../../etc/passwd") are
    // prevented by path cleaning before mount resolution.
    ```

##### R2: `MkdirAll`

*   **Technical Design**:
    ```go
    // MkdirAll creates a directory at the specified virtual path, along with any
    // necessary parent directories. It is equivalent to os.MkdirAll.
    //
    // If the directory already exists, MkdirAll does nothing and returns nil
    // (idempotent behavior).
    //
    // Arguments:
    //   - path: The virtual path where the directory should be created.
    //   - perm: The permission bits for newly created directories (e.g. 0755).
    //
    // Returns an error if the path cannot be resolved (not mounted) or if
    // the directory creation fails on the host filesystem.
    func (v *VirtualEnvironment) MkdirAll(path string, perm os.FileMode) error {
        realPath, err := v.ResolvePath(path)
        if err != nil {
            return err
        }
        return os.MkdirAll(realPath, perm)
    }
    ```

##### R3: `Stat`

*   **Technical Design**:
    ```go
    // Stat returns the os.FileInfo for the file or directory at the specified
    // virtual path. It is equivalent to os.Stat.
    //
    // Arguments:
    //   - path: The virtual path to inspect.
    //
    // Returns the file information, or an error if the path cannot be resolved
    // (not mounted) or if the file does not exist.
    func (v *VirtualEnvironment) Stat(path string) (os.FileInfo, error) {
        realPath, err := v.ResolvePath(path)
        if err != nil {
            return nil, err
        }
        return os.Stat(realPath)
    }
    ```

##### R4: `Exists`

*   **Technical Design**:
    ```go
    // Exists checks whether a file or directory exists at the specified virtual path.
    //
    // Arguments:
    //   - path: The virtual path to check.
    //
    // Returns:
    //   - (true, nil) if the file or directory exists.
    //   - (false, nil) if the path resolves successfully but the file does not exist.
    //   - (false, error) if the path cannot be resolved (e.g. not mounted).
    func (v *VirtualEnvironment) Exists(path string) (bool, error) {
        realPath, err := v.ResolvePath(path)
        if err != nil {
            return false, err
        }
        _, err = os.Stat(realPath)
        if err != nil {
            if os.IsNotExist(err) {
                return false, nil
            }
            return false, err
        }
        return true, nil
    }
    ```

##### R5: `Rename`

*   **Technical Design**:
    ```go
    // Rename renames (moves) a file or directory from oldPath to newPath within
    // the virtual filesystem. It is equivalent to os.Rename.
    //
    // Both paths must resolve to the same mount point. Cross-mount rename
    // operations are not supported and will return an error.
    //
    // Arguments:
    //   - oldPath: The current virtual path of the file or directory.
    //   - newPath: The desired new virtual path.
    //
    // Returns an error if either path cannot be resolved, if the paths belong
    // to different mount points, or if the rename operation fails.
    func (v *VirtualEnvironment) Rename(oldPath, newPath string) error {
        realOld, err := v.ResolvePath(oldPath)
        if err != nil {
            return err
        }
        realNew, err := v.ResolvePath(newPath)
        if err != nil {
            return err
        }
        // Cross-mount check: ensure both paths share the same mount point root
        oldMount := v.findMountRoot(oldPath)
        newMount := v.findMountRoot(newPath)
        if oldMount != newMount {
            return fmt.Errorf("cross-mount rename not supported: %s -> %s", oldPath, newPath)
        }
        return os.Rename(realOld, realNew)
    }
    ```
    Also add a private helper `findMountRoot`:
    ```go
    // findMountRoot returns the virtual mount point prefix that best matches
    // the given virtual path. Returns empty string if no mount matches.
    func (v *VirtualEnvironment) findMountRoot(virtualPath string) string {
        p := virtualPath
        if !strings.HasPrefix(p, "/") {
            p = vpath.Join(v.cwd, p)
        }
        p = vpath.Clean(p)

        var bestMatch string
        for virt := range v.mounts {
            if strings.HasPrefix(p, virt) && len(virt) > len(bestMatch) {
                bestMatch = virt
            }
        }
        return bestMatch
    }
    ```

##### R6: `RemoveAll`

*   **Technical Design**:
    ```go
    // RemoveAll removes the file or directory at the specified virtual path,
    // including all children if it is a directory. It is equivalent to os.RemoveAll.
    //
    // As a safety measure, removing a mount point root directory is prohibited
    // and will return an error. This prevents accidental deletion of entire
    // mounted volumes.
    //
    // Arguments:
    //   - path: The virtual path to remove.
    //
    // Warnings:
    //   - This operation is permanent and recursive.
    //   - Mount point roots cannot be removed.
    //
    // Returns an error if the path cannot be resolved, if the path is a mount
    // point root, or if the removal fails.
    func (v *VirtualEnvironment) RemoveAll(path string) error {
        realPath, err := v.ResolvePath(path)
        if err != nil {
            return err
        }
        // Safety guard: prevent removal of mount point roots
        for _, hostPath := range v.mounts {
            if filepath.Clean(realPath) == filepath.Clean(hostPath) {
                return fmt.Errorf("cannot remove mount point root: %s", path)
            }
        }
        return os.RemoveAll(realPath)
    }
    ```

##### R7: `AppendFile`

*   **Technical Design**:
    ```go
    // AppendFile appends data to the file at the specified virtual path.
    // If the file does not exist, it is created with permission 0644.
    // If the file exists, data is appended to the end.
    //
    // Arguments:
    //   - path: The virtual path of the file.
    //   - data: The content to append.
    //
    // Returns an error if the path cannot be resolved (not mounted) or if
    // the write operation fails.
    func (v *VirtualEnvironment) AppendFile(path string, data []byte) error {
        realPath, err := v.ResolvePath(path)
        if err != nil {
            return err
        }
        f, err := os.OpenFile(realPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
        if err != nil {
            return err
        }
        defer f.Close()
        _, err = f.Write(data)
        return err
    }
    ```

##### R8: `MkdirTemp`

*   **Technical Design**:
    ```go
    // MkdirTemp creates a new temporary directory in the virtual directory dir
    // with a name that matches the pattern. It is similar to os.MkdirTemp but
    // operates within the virtual filesystem.
    //
    // The pattern follows the same rules as os.MkdirTemp: if it includes a "*",
    // the random string replaces the "*"; otherwise, the random string is appended.
    //
    // Unlike os.MkdirTemp, this method returns a virtual path (not a host path),
    // allowing the caller to use it with other VirtualEnvironment methods.
    //
    // Arguments:
    //   - dir: The virtual directory in which to create the temporary directory.
    //   - pattern: The pattern for the temporary directory name (e.g. "tmp-*").
    //
    // Returns the virtual path of the created temporary directory, or an error
    // if the directory cannot be resolved or creation fails.
    //
    // Notes:
    //   - The caller is responsible for removing the directory when it is no longer
    //     needed, using RemoveAll.
    func (v *VirtualEnvironment) MkdirTemp(dir, pattern string) (string, error) {
        realDir, err := v.ResolvePath(dir)
        if err != nil {
            return "", err
        }
        realPath, err := os.MkdirTemp(realDir, pattern)
        if err != nil {
            return "", err
        }
        // Convert host path back to virtual path
        baseName := filepath.Base(realPath)
        virtualPath := vpath.Join(dir, baseName)
        return virtualPath, nil
    }
    ```

##### R9: `CreateTemp`

*   **Technical Design**:
    ```go
    // CreateTemp creates a new temporary file in the virtual directory dir
    // with a name that matches the pattern. It is similar to os.CreateTemp but
    // returns a virtual path instead of an *os.File handle.
    //
    // The pattern follows the same rules as os.CreateTemp: if it includes a "*",
    // the random string replaces the "*"; otherwise, the random string is appended.
    //
    // The file is created empty and immediately closed. Use WriteFile or AppendFile
    // to write content to it.
    //
    // Arguments:
    //   - dir: The virtual directory in which to create the temporary file.
    //   - pattern: The pattern for the temporary file name (e.g. "log-*.txt").
    //
    // Returns the virtual path of the created temporary file, or an error
    // if the directory cannot be resolved or creation fails.
    func (v *VirtualEnvironment) CreateTemp(dir, pattern string) (string, error) {
        realDir, err := v.ResolvePath(dir)
        if err != nil {
            return "", err
        }
        f, err := os.CreateTemp(realDir, pattern)
        if err != nil {
            return "", err
        }
        // Close immediately; we return only the path
        name := f.Name()
        f.Close()
        // Convert host path back to virtual path
        baseName := filepath.Base(name)
        virtualPath := vpath.Join(dir, baseName)
        return virtualPath, nil
    }
    ```

##### O1: `WriteFile` godoc 更新

*   **Logic**: 既存の `WriteFile` の godoc コメントに、親ディレクトリが存在しない場合のエラーについて注記を追加:
    ```go
    // WriteFile writes data to a file at the specified virtual path.
    // The file is created if it does not exist, or truncated if it does.
    // The permission is fixed to 0644.
    //
    // Arguments:
    //   - path: The virtual path to write to.
    //   - data: The content to write.
    //
    // Returns an error if the path cannot be resolved (not mounted) or if the write fails.
    //
    // Notes:
    //   - The parent directory must already exist. If it does not, use MkdirAll
    //     to create it before calling WriteFile.
    ```

## Step-by-Step Implementation Guide

### Phase 1: Test First (TDD Red)

- [x] **Step 1**: Create `virtual_env_test.go` with all test functions.
    *   Create helper `setupTestVEnv(t *testing.T) (*VirtualEnvironment, string)`
    *   Create helper `setupMultiMountVEnv(t *testing.T) (*VirtualEnvironment, string, string)`
    *   Write all 26 test cases as specified in Proposed Changes > `virtual_env_test.go`
    *   Tests will fail at this point (methods don't exist yet)

### Phase 2: Implementation (TDD Green)

- [x] **Step 2**: Rename `resolvePath` → `ResolvePath` in `virtual_env.go`.
    *   Change method definition at line 94
    *   Update all 11 internal call sites (lines 154, 173, 210, 234, 238, 257, 270, 292, 323, 367)
    *   Update godoc comment to public-facing documentation

- [x] **Step 3**: Add helper method `findMountRoot` to `virtual_env.go`.
    *   Private method, no godoc export requirement
    *   Used by `Rename` for cross-mount detection

- [x] **Step 4**: Add `MkdirAll` method.
- [x] **Step 5**: Add `Stat` method.
- [x] **Step 6**: Add `Exists` method.
- [x] **Step 7**: Add `Rename` method (depends on `findMountRoot` from Step 3).
- [x] **Step 8**: Add `RemoveAll` method with mount point guard.
- [x] **Step 9**: Add `AppendFile` method.
- [x] **Step 10**: Add `MkdirTemp` method.
- [x] **Step 11**: Add `CreateTemp` method.
- [x] **Step 12**: Update `WriteFile` godoc comment (O1).

### Phase 3: Build & Verify

- [x] **Step 13**: Run `./scripts/process/build.sh` — fix any compilation or unit test failures.
- [x] **Step 14**: Run `./scripts/process/integration_test.sh` — ensure no regressions.

## Verification Plan

### Automated Verification

1.  **Build & Unit Tests**:
    Run the build script.
    ```bash
    ./scripts/process/build.sh
    ```

2.  **Integration Tests**:
    Run integration tests to ensure no regressions from the `ResolvePath` rename.
    ```bash
    ./scripts/process/integration_test.sh
    ```
    *   **Log Verification**: All existing tests pass. No "path not mounted" errors from the rename.

## Documentation

No external specification documents require updates. The godoc comments on the source code serve as the primary documentation (requirement C1).
