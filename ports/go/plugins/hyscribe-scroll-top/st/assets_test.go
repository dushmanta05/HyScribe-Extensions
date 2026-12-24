// SPDX-License-Identifier: AGPL-3.0-or-later

package st

import (
	"bufio"
	"os"
	"strings"
	"testing"
)

// TestShippedFiles checks that every file the port names is one build.sh
// ships (public.sha256), and that the images it offers are the ones there.
func TestShippedFiles(t *testing.T) {
	f, err := os.Open("../public.sha256")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	shipped := map[string]bool{}
	images := map[string]bool{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		_, file, ok := strings.Cut(sc.Text(), "  ")
		if !ok {
			t.Fatalf("line %q", sc.Text())
		}
		shipped[file] = true
		if name, ok := strings.CutPrefix(file, "includes/assets/icons/"); ok {
			images[name] = true
		}
	}
	for _, path := range []string{ScriptPath, StylePath, FontAwesomePath} {
		if !shipped[path] {
			t.Errorf("%s is not shipped", path)
		}
	}
	for _, n := range Images {
		if !images[n+".png"] {
			t.Errorf("image %s.png is not shipped", n)
		}
		delete(images, n+".png")
	}
	for n := range images {
		t.Errorf("image %s is shipped but not offered", n)
	}
}
