# VirtualEnvironment ファイル操作メソッド拡張 & ResolvePath 公開

## 背景 (Background)

`VirtualEnvironment` は、Kuniumi フレームワークにおいてサンドボックス化されたファイルシステム操作を提供する中核コンポーネントである。現在、基本的なファイルの読み書き（`WriteFile`, `ReadFile`, `RewriteFile`）やファイル管理（`CopyFile`, `RemoveFile`, `Chmod`）、ディレクトリ操作（`ListFile`, `FindFile`, `ChangeCurrentDirectory`）を提供しているが、以下の課題がある。

### 課題1: 基本的なファイルシステム操作の不足

一般的なファイル操作ユーティリティとして提供されている割に、**ディレクトリ作成** (`MkdirAll`) のような最も基本的な操作が欠落している。これにより、KCP コンテナ環境でファイルを書き込む際に、事前にディレクトリが存在しないとエラーになるという実際の問題が発生している（参照: RegisterUser でのディレクトリ不在エラー）。

他にも、ファイルの存在確認、メタデータ取得、リネーム/移動、ディレクトリの再帰削除、ファイルへの追記といった一般的に期待される操作が不足しており、利用者は `VirtualEnvironment` だけでは基本的なファイル管理ワークフローを完結できない。

### 課題2: `resolvePath` が非公開

`resolvePath` メソッドは現在小文字始まりで非公開（unexported）となっている。このため、利用者が `VirtualEnvironment` を拡張して独自のファイル操作を追加しようとしても、仮想パス→実パスの変換ロジックにアクセスできず、以下の問題が生じる:

- マウントポイント解決ロジックの重複実装が必要になる
- `VirtualEnvironment` の外部でファイル操作を行う際にサンドボックスの一貫性が崩れる
- フレームワーク利用者が高度なファイル操作（例: ストリーム操作、mmap、独自のファイルフォーマット処理）を安全に行えない

---

## 要件 (Requirements)

### 必須要件

#### R1: `ResolvePath` の公開

- 現在の `resolvePath` メソッドを `ResolvePath` にリネームし、公開（exported）メソッドとする。
- シグネチャ: `func (v *VirtualEnvironment) ResolvePath(virtualPath string) (string, error)`
- 既存の内部呼び出し箇所はすべて `ResolvePath` に更新する。
- 振る舞いは既存のまま変更しない（仮想パス→実パスの解決、マウントポイントチェック、パス正規化）。

#### R2: `MkdirAll` — ディレクトリの再帰作成

- シグネチャ: `func (v *VirtualEnvironment) MkdirAll(path string, perm os.FileMode) error`
- 指定された仮想パスにディレクトリを再帰的に作成する（`os.MkdirAll` 相当）。
- 既に存在する場合はエラーにしない。
- マウントされていないパスが指定された場合はエラーを返す。

#### R3: `Stat` — ファイル/ディレクトリのメタデータ取得

- シグネチャ: `func (v *VirtualEnvironment) Stat(path string) (os.FileInfo, error)`
- 指定された仮想パスの `os.FileInfo` を返す。
- マウントされていないパスが指定された場合はエラーを返す。

#### R4: `Exists` — 存在確認

- シグネチャ: `func (v *VirtualEnvironment) Exists(path string) (bool, error)`
- 指定された仮想パスにファイルまたはディレクトリが存在するかを返す。
- パス解決エラー（マウントされていない等）の場合は `false` とエラーを返す。
- パス解決は成功したがファイルが存在しない場合は `false, nil` を返す。

#### R5: `Rename` — ファイル/ディレクトリのリネーム・移動

- シグネチャ: `func (v *VirtualEnvironment) Rename(oldPath, newPath string) error`
- `os.Rename` 相当の操作を仮想パス経由で行う。
- 両方のパスが同一または互換のマウントポイントに属している必要がある（異なるマウントポイント間の移動はエラー）。

#### R6: `RemoveAll` — ディレクトリの再帰削除

- シグネチャ: `func (v *VirtualEnvironment) RemoveAll(path string) error`
- 指定された仮想パスのファイルまたはディレクトリを再帰的に削除する（`os.RemoveAll` 相当）。
- マウントポイントのルート自体の削除は禁止し、エラーを返す（安全性確保）。

#### R7: `AppendFile` — ファイルへの追記

- シグネチャ: `func (v *VirtualEnvironment) AppendFile(path string, data []byte) error`
- 指定された仮想パスのファイルに `data` を追記する。
- ファイルが存在しない場合は新規作成する。
- パーミッションは 0644 固定とする。

#### R8: `MkdirTemp` — 一時ディレクトリの作成

- シグネチャ: `func (v *VirtualEnvironment) MkdirTemp(dir, pattern string) (string, error)`
- 指定された仮想ディレクトリ `dir` の下に、`pattern` に基づいた一意な名前の一時ディレクトリを作成する（`os.MkdirTemp` 相当）。
- 返り値は作成されたディレクトリの **仮想パス** とする（ホストパスではない）。
- `dir` がマウントされていない場合はエラーを返す。
- 利用者は不要になった一時ディレクトリを `RemoveAll` で明示的に削除する責任を持つ。

#### R9: `CreateTemp` — 一時ファイルの作成

- シグネチャ: `func (v *VirtualEnvironment) CreateTemp(dir, pattern string) (string, error)`
- 指定された仮想ディレクトリ `dir` の下に、`pattern` に基づいた一意な名前の一時ファイルを作成する（`os.CreateTemp` 相当）。
- 返り値は作成されたファイルの **仮想パス** とする（ホストパスではない）。
- ファイルは空の状態で作成され、即座にクローズされる（`os.CreateTemp` との違い: ファイルハンドルではなくパスを返す）。
- `dir` がマウントされていない場合はエラーを返す。

### 任意要件

#### O1: `WriteFile` のディレクトリ自動作成オプション検討

- 現在の `WriteFile` は親ディレクトリが存在しない場合にエラーになる。
- `MkdirAll` の追加により、利用者は明示的にディレクトリを作成してから `WriteFile` を呼ぶことが可能になるため、`WriteFile` 自体の挙動変更は行わない。
- ただし、この設計判断はドキュメント（godoc コメント）に明記する。

### 横断的要件

#### C1: ソースコードの godoc コメント充実

ドキュメンテーションの一環として、全ての新規・変更メソッドに対して充実した godoc コメントを記載する。

- **必須記載項目**:
  - メソッドの目的と概要（1行サマリー + 詳細説明）
  - 引数（`Arguments`）: 各引数の名前、型、意味、制約
  - 戻り値: 正常時と異常時それぞれの返却値の説明
  - エラー条件: どのような状況でエラーが返るか
  - 注意事項（`Warnings` / `Notes`）: 副作用、パーミッション、呼び出し側の責任など
- **一貫性**: 既存メソッド（`WriteFile`, `ReadFile`, `CopyFile` 等）のコメントスタイルに合わせる
- **公開メソッド `ResolvePath`**: 外部利用者が安全に使えるよう、利用ガイダンスとセキュリティ上の注意（マウント外アクセス防止の仕組み）を明記する

---

## 実現方針 (Implementation Approach)

### 方針1: `resolvePath` → `ResolvePath` のリネーム

1. メソッド名を `resolvePath` → `ResolvePath` に変更する。
2. `virtual_env.go` 内の全呼び出し箇所（約11箇所）を更新する。
3. godoc コメントを更新し、公開メソッドとしての利用ガイダンスを追加する。

### 方針2: 新規メソッドの追加

全メソッドは `virtual_env.go` に追加する。各メソッドは以下の共通パターンに従う:

```go
func (v *VirtualEnvironment) MethodName(path string, ...) (return, error) {
    realPath, err := v.ResolvePath(path)
    if err != nil {
        return ..., err
    }
    // os パッケージの対応関数を呼び出し
    return os.Xxx(realPath, ...)
}
```

### 方針3: `RemoveAll` の安全ガード

`RemoveAll` はマウントポイント自体の削除を防ぐ安全ガードを実装する:

```go
func (v *VirtualEnvironment) RemoveAll(path string) error {
    // パス解決
    realPath, err := v.ResolvePath(path)
    if err != nil {
        return err
    }
    // マウントポイントルートの削除防止
    for _, hostPath := range v.mounts {
        if realPath == hostPath {
            return fmt.Errorf("cannot remove mount point root: %s", path)
        }
    }
    return os.RemoveAll(realPath)
}
```

### ファイル構成

| ファイル | 変更内容 |
|----------|----------|
| `virtual_env.go` | `resolvePath` → `ResolvePath` リネーム、新規メソッド9つ追加 |
| `virtual_env_test.go` | 新規作成。全メソッドの単体テスト |

---

## 検証シナリオ (Verification Scenarios)

### シナリオ1: ディレクトリ作成とファイル書き込みの連携

1. `VirtualEnvironment` をマウントポイント付きで作成する
2. `MkdirAll("/workspace/users/alice", 0755)` を呼び出す
3. `WriteFile("/workspace/users/alice/profile.json", data)` を呼び出す
4. `ReadFile("/workspace/users/alice/profile.json", 0, len(data))` で書き込んだ内容を読み取れることを確認する

### シナリオ2: ResolvePath の外部利用

1. `VirtualEnvironment` をマウントポイント付きで作成する
2. `ResolvePath("/workspace/data")` を呼び出す
3. 返却値が期待するホストパスと一致することを確認する
4. マウントされていないパス `ResolvePath("/unmounted/path")` がエラーを返すことを確認する

### シナリオ3: Exists と Stat

1. 存在するファイルパスに対して `Exists` が `true, nil` を返すことを確認する
2. 存在しないファイルパスに対して `Exists` が `false, nil` を返すことを確認する
3. `Stat` が正しい `FileInfo`（サイズ、IsDir 等）を返すことを確認する

### シナリオ4: Rename

1. ファイルを作成し、`Rename` で別名に変更する
2. 旧パスにファイルが存在しないことを `Exists` で確認する
3. 新パスにファイルが存在し、内容が同じであることを確認する

### シナリオ5: RemoveAll の安全ガード

1. ディレクトリとその中にファイルを作成する
2. `RemoveAll` でディレクトリごと削除できることを確認する
3. マウントポイントのルートパスを `RemoveAll` に渡した場合にエラーが返ることを確認する

### シナリオ6: AppendFile

1. `WriteFile` でファイルを作成する
2. `AppendFile` でデータを追記する
3. `ReadFile` で全内容を読み取り、元のデータ + 追記データが連結されていることを確認する
4. 存在しないファイルに `AppendFile` した場合に新規作成されることを確認する

### シナリオ7: MkdirTemp による一時ディレクトリの利用

1. `MkdirTemp("/workspace", "tmp-*")` を呼び出す
2. 返却された仮想パスが `/workspace/tmp-XXXXXX` の形式であることを確認する
3. 返却されたパスに `WriteFile` でファイルを書き込めることを確認する
4. `RemoveAll` で一時ディレクトリを削除する
5. `Exists` で削除されたことを確認する

### シナリオ8: CreateTemp による一時ファイルの利用

1. `CreateTemp("/workspace", "log-*.txt")` を呼び出す
2. 返却された仮想パスが `/workspace/log-XXXXXX.txt` の形式であることを確認する
3. 返却されたパスに `WriteFile` でデータを書き込めることを確認する
4. `RemoveFile` で一時ファイルを削除する

---

## テスト項目 (Testing for the Requirements)

### 単体テスト（`virtual_env_test.go` 新規作成）

| 要件 | テストケース | テスト関数名 |
|------|-------------|-------------|
| R1 | 公開パスからマウント済みパスの解決 | `TestResolvePath_Mounted` |
| R1 | 未マウントパスのエラー | `TestResolvePath_NotMounted` |
| R1 | 相対パス（CWD基準）の解決 | `TestResolvePath_RelativePath` |
| R2 | 再帰的ディレクトリ作成 | `TestMkdirAll_CreateNested` |
| R2 | 既存ディレクトリへの冪等性 | `TestMkdirAll_AlreadyExists` |
| R2 | 未マウントパスのエラー | `TestMkdirAll_NotMounted` |
| R3 | ファイルの Stat | `TestStat_File` |
| R3 | ディレクトリの Stat | `TestStat_Directory` |
| R3 | 存在しないパスの Stat | `TestStat_NotFound` |
| R4 | 存在するファイル | `TestExists_FileExists` |
| R4 | 存在しないファイル | `TestExists_FileNotFound` |
| R4 | 未マウントパスのエラー | `TestExists_NotMounted` |
| R5 | ファイルの Rename | `TestRename_File` |
| R5 | 異なるマウントポイント間のエラー | `TestRename_CrossMount` |
| R6 | ディレクトリの再帰削除 | `TestRemoveAll_Directory` |
| R6 | マウントポイント削除の防止 | `TestRemoveAll_MountPointGuard` |
| R7 | 既存ファイルへの追記 | `TestAppendFile_Existing` |
| R7 | 新規ファイルへの追記 | `TestAppendFile_NewFile` |
| R8 | 一時ディレクトリの作成 | `TestMkdirTemp_Create` |
| R8 | 一時ディレクトリ名のパターン反映 | `TestMkdirTemp_Pattern` |
| R8 | 未マウントパスのエラー | `TestMkdirTemp_NotMounted` |
| R8 | 返却パスが仮想パスであること | `TestMkdirTemp_ReturnsVirtualPath` |
| R9 | 一時ファイルの作成 | `TestCreateTemp_Create` |
| R9 | 一時ファイル名のパターン反映 | `TestCreateTemp_Pattern` |
| R9 | 未マウントパスのエラー | `TestCreateTemp_NotMounted` |
| R9 | 返却パスが仮想パスであること | `TestCreateTemp_ReturnsVirtualPath` |

### 検証コマンド

```bash
# 全体ビルド & 単体テスト
./scripts/process/build.sh

# 統合テスト
./scripts/process/integration_test.sh
```

### 既存テストへの影響

- `resolvePath` → `ResolvePath` のリネームは、現在のところ外部からの呼び出しが存在しないため、破壊的変更にはならない。
- 既存の `WriteFile`, `ReadFile` 等のメソッドは内部で `ResolvePath`（旧 `resolvePath`）を呼ぶだけであり、シグネチャや振る舞いに変更はないため、既存の統合テストにも影響しない。
