//go:build darwin || linux

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/l-programming-language/l/internal/cargocache"
	nativetest "github.com/l-programming-language/l/internal/testsupport/native"
)

func TestOwnedLibraryCachePreservesABAInputs(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	cache, target := t.TempDir(), t.TempDir()
	const support = "support/library"
	supportManifest := "[package]\nname = \"shared_values\"\nversion = \"0.0.0\"\nedition = \"2024\"\nautobins = false\n[lib]\nname = \"shared_values\"\npath = \"src/lib.rs\"\n"
	library, err := readCargoPackage([]byte(supportManifest))
	if err != nil {
		t.Fatal(err)
	}
	var retained []struct{ executable, output string }
	var firstInputs string
	for index, step := range []struct {
		graph, value, marker string
	}{{"A", "one", "first"}, {"A", "one", "changed-entry"}, {"B", "one", "second"}, {"A", "one", "first"}, {"B", "two", "changed-library"}, {"A", "one", "restored"}} {
		member := "entry_" + strings.ToLower(step.graph)
		entryManifest := fmt.Sprintf("[package]\nname = %q\nversion = \"0.0.0\"\nedition = \"2024\"\n[dependencies]\nshared_values = { path = \"../support/library\" }\n", "library_cache_"+member)
		entry, err := readCargoPackage([]byte(entryManifest))
		if err != nil {
			t.Fatal(err)
		}
		lock, err := cargoWorkspaceLock([]*cargoPackage{entry, library})
		if err != nil {
			t.Fatal(err)
		}
		files := map[string][]byte{
			"Cargo.toml":            []byte(fmt.Sprintf("[workspace]\nresolver = \"3\"\nmembers = [%q, \"support/library\"]\n", member)),
			"Cargo.lock":            lock,
			member + "/Cargo.toml":  []byte(entryManifest),
			member + "/src/main.rs": []byte(fmt.Sprintf("fn main() { println!(\"%s:{}:{}\", shared_values::value(), shared_values::origin()); }\n", step.marker)),
			support + "/Cargo.toml": []byte(supportManifest),
			support + "/src/lib.rs": []byte(fmt.Sprintf("pub fn value() -> &'static str { %q }\npub fn origin() -> &'static str { env!(\"CARGO_MANIFEST_DIR\") }\n", step.value)),
		}
		source := nativetest.Materialize(t, files)
		inputs, err := cargocache.StageCurrent(source, cache, "")
		if err != nil {
			t.Fatal(err)
		}
		if firstInputs == "" {
			firstInputs = inputs
		} else if inputs != firstInputs {
			t.Fatalf("graph changed canonical library path: %q != %q", inputs, firstInputs)
		}
		other := "entry_a"
		if member == other {
			other = "entry_b"
		}
		if _, err := os.Lstat(filepath.Join(inputs, other)); !os.IsNotExist(err) {
			t.Fatalf("unexpected native member in current graph: %s: %v", other, err)
		}
		if err := cargocache.Activate(inputs, target); err != nil {
			t.Fatal(err)
		}
		command := exec.CommandContext(ctx, "cargo", "+"+nativeToolchainVersion, "build", "--workspace", "--frozen", "--message-format=json", "--manifest-path", filepath.Join(inputs, "Cargo.toml"), "--target", "host-tuple", "--target-dir", target)
		command.Env = cargoBuildEnvironment()
		var stdout, stderr bytes.Buffer
		command.Stdout, command.Stderr = &stdout, &stderr
		if err := command.Run(); err != nil {
			t.Fatalf("build %d: %v\n%s\n%s", index, err, stdout.Bytes(), stderr.Bytes())
		}
		artifacts, failed := cargoMessages(stdout.Bytes())
		if failed || len(artifacts) != 1 {
			t.Fatalf("native build %d artifacts = %v", index, artifacts)
		}
		t.Logf("actual shared library build %d: Cargo fresh=%v", index, cargoFresh(t, stdout.Bytes(), "shared_values"))
		executable := filepath.Join(t.TempDir(), "entry")
		if err := copyCargoArtifact(artifacts[0].Executable, executable); err != nil {
			t.Fatal(err)
		}
		nativetest.AssertNativeArtifact(t, executable)
		output, err := exec.CommandContext(ctx, executable).CombinedOutput()
		// Cargo preserves the spelling of the explicitly selected manifest
		// directory in this macro, including macOS's /var path alias.
		origin := filepath.Join(inputs, support)
		want := step.marker + ":" + step.value + ":" + origin + "\n"
		if err != nil || string(output) != want {
			t.Fatalf("build %d used stale source/library: %q %v", index, output, err)
		}
		retained = append(retained, struct{ executable, output string }{executable, want})
	}
	for index, snapshot := range retained {
		output, err := exec.CommandContext(ctx, snapshot.executable).CombinedOutput()
		if err != nil || string(output) != snapshot.output {
			t.Fatalf("earlier snapshot %d changed after later builds: %q %v", index, output, err)
		}
	}
}

func cargoFresh(t *testing.T, data []byte, target string) bool {
	t.Helper()
	for _, line := range bytes.Split(data, []byte{'\n'}) {
		var event struct {
			Reason, Executable string
			Target             struct{ Name string }
			Fresh              *bool
		}
		if json.Unmarshal(line, &event) == nil && event.Reason == "compiler-artifact" && event.Fresh != nil && (event.Target.Name == target || event.Executable == target) {
			return *event.Fresh
		}
	}
	t.Fatalf("Cargo omitted artifact freshness for %s", target)
	return false
}

func TestCallableCLICache(t *testing.T) {
	cli, home, project := nativetest.InstalledCLI(t), t.TempDir(), t.TempDir()
	user, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	env := []string{"HOME=" + home, "XDG_CACHE_HOME=" + home}
	for name, suffix := range map[string]string{"CARGO_HOME": ".cargo", "RUSTUP_HOME": ".rustup"} {
		if os.Getenv(name) == "" {
			env = append(env, name+"="+filepath.Join(user, suffix))
		}
	}
	build := func(label string, warm bool) string {
		t.Helper()
		probe, dir := nativetest.CLIProbe(t), t.TempDir()
		source := strings.Replace(fetch+nativeWrap+copies, "after", label, 1)
		file := writeNativeEvidenceFile(t, filepath.Join(project, "main.l"), []byte(source))
		exe := filepath.Join(dir, "main")
		stdout, stderr, err := runBuildCommand(t, cli, project, append(probe.Env(nil), env...), "build", "--output-dir", dir, file)
		if err != nil || string(stdout) != exe+"\n" || len(stderr) != 0 {
			t.Fatalf("build %s: %v %s %s", label, err, stdout, stderr)
		}
		probe.AssertPublished(t, exe)
		records, err := filepath.Glob(filepath.Join(probe.Directory, "cargo.*.jsonl"))
		if err != nil || len(records) != 1 {
			t.Fatalf("Cargo records %v: %v", records, err)
		}
		data := readNativeEvidenceFile(t, records[0])
		artifacts, failed := cargoMessages(data)
		if failed || len(artifacts) != 1 {
			t.Fatalf("Cargo artifacts %+v", artifacts)
		}
		path := artifacts[0].Executable
		slot, _, ok := strings.Cut(path, "/target/")
		if !ok || !strings.HasPrefix(slot, home+"/") || !strings.HasPrefix(filepath.Base(slot), "shard-") || cargoFresh(t, data, path) != warm {
			t.Fatalf("want fresh=%t for %s, got %s", warm, label, path)
		}
		expected := strings.Replace(copied, "after", label, 1)
		checkPublishedApp(t, exe, expected)
		hash := nativetest.NativeArtifactHash(t, exe)
		t.Logf("source %s, slot %s, fresh=%t, sha256=%s", label, slot, warm, hash)
		t.Cleanup(func() {
			if nativetest.NativeArtifactHash(t, exe) != hash {
				t.Fatal("retained entry changed")
			}
			checkPublishedApp(t, exe, expected)
		})
		return slot
	}
	// One more program than cache slots guarantees an A/B/A replacement.
	seen := map[string]string{}
	for i := 0; i <= cargoBuildSlots; i++ {
		label := fmt.Sprint(i)
		slot := build(label, false)
		if build(label, true) != slot {
			t.Fatal("warm slot changed")
		}
		if original, ok := seen[slot]; ok {
			if build(original, false) != slot || build(original, true) != slot {
				t.Fatal("restore slot changed")
			}
			return
		}
		seen[slot] = label
	}
	t.Fatal("no slot reused")
}
