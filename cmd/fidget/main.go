// Command fidget puts a pop-it board on your Windows desktop: pop the
// bubbles, clear the board, watch it reset.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/lumiocraft/fidget/internal/popit"
)

// version is stamped by build.ps1 / the release workflow; the default
// matches the latest changelog entry so plain `go build` (as the README
// shows) still reports a real version.
var version = "1.0.1"

type options struct {
	Scale float64
	Skin  string
}

func main() {
	var (
		showVersion = flag.Bool("version", false, "print the version and exit")
		scale       = flag.Float64("scale", 0, "size override (0.6 tiny .. 1.4 large); default uses your saved size")
		skinKey     = flag.String("theme", "", "colour style to start with (candy, matcha, spice, mono)")
		selftest    = flag.Bool("selftest", false, "run a short self-test of the board and the overlay, then exit")
		makeGIF     = flag.Bool("gif", false, "render the demo GIF and colour sheet into assets/ and exit")
	)
	flag.Parse()

	if err := checkScale(*scale); err != nil {
		fmt.Fprintln(os.Stderr, "fidget:", err)
		os.Exit(2)
	}
	if err := checkSkin(*skinKey); err != nil {
		fmt.Fprintln(os.Stderr, "fidget:", err)
		os.Exit(2)
	}

	if *showVersion {
		fmt.Println("fidget", version)
		return
	}
	if *makeGIF {
		if err := writeAssets("assets"); err != nil {
			fmt.Fprintln(os.Stderr, "gif:", err)
			os.Exit(1)
		}
		fmt.Println("wrote assets/demo.gif and assets/themes.png")
		return
	}
	if *selftest {
		if err := selftestAll(); err != nil {
			fmt.Fprintln(os.Stderr, "selftest failed:", err)
			os.Exit(1)
		}
		fmt.Println("selftest ok: board, colours and overlay frames")
		return
	}
	if err := runOverlay(version, options{Scale: *scale, Skin: *skinKey}); err != nil {
		fmt.Fprintln(os.Stderr, "fidget:", err)
		os.Exit(1)
	}
}

// checkScale accepts 0 (use the saved size) or a value in 0.6 to 1.4.
func checkScale(v float64) error {
	if v != 0 && (v < 0.6 || v > 1.4) {
		return fmt.Errorf("-scale must be between 0.6 and 1.4 (0 uses your saved size)")
	}
	return nil
}

// checkSkin accepts an empty key or one of the known colour styles.
func checkSkin(key string) error {
	if key == "" {
		return nil
	}
	var keys []string
	for _, s := range popit.Skins {
		if s.Key == key {
			return nil
		}
		keys = append(keys, s.Key)
	}
	return fmt.Errorf("unknown theme %q, pick one of: %s", key, strings.Join(keys, ", "))
}

func writeAssets(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := popit.WriteDemoGIF(filepath.Join(dir, "demo.gif"), 0); err != nil {
		return err
	}
	return popit.WriteSheet(filepath.Join(dir, "themes.png"))
}

func selftestAll() error {
	m := popit.NewModel(1)
	if m.Remaining() != 20 {
		return fmt.Errorf("board did not start full")
	}
	l := popit.LayoutFor(400, 320)
	if !m.Pop(l.Center(0, 0), 400, 320) {
		return fmt.Errorf("pop failed")
	}
	for _, s := range popit.Skins {
		c := popit.NewCanvas(200, 160, 2)
		popit.Draw(c, s, m.Pose(popit.Point{}, 100), 0, 0, 100)
		img := c.Downsample()
		opaque := 0
		for i := 3; i < len(img.Pix); i += 4 {
			if img.Pix[i] > 0 {
				opaque++
			}
		}
		if opaque < 500 {
			return fmt.Errorf("theme %s drew almost nothing", s.Key)
		}
	}
	return selftestOverlay()
}
