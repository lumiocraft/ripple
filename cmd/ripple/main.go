// Command ripple draws a soft ripple and a few sparks wherever you
// click, on top of everything, without ever getting in the way of the click.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/lumiocraft/ripple/internal/fx"
)

var version = "dev"

type options struct {
	Scale float64
	Skin  string
}

func main() {
	var (
		showVersion = flag.Bool("version", false, "print the version and exit")
		scale       = flag.Float64("scale", 0, "effect size override (0.7 small, 1 medium, 1.5 large)")
		skinKey     = flag.String("theme", "", "colour style to start with (pastel, neon, ink, moss, sunset, crimson, toxic, clay, gold)")
		selftest    = flag.Bool("selftest", false, "run a short self-test of the effects and the overlay, then exit")
		makeGIF     = flag.Bool("gif", false, "render the demo GIF and palette sheet into assets/ and exit")
	)
	flag.Parse()

	if *showVersion {
		fmt.Println("ripple", version)
		return
	}
	if *makeGIF {
		if err := writeAssets("assets"); err != nil {
			fmt.Fprintln(os.Stderr, "gif:", err)
			os.Exit(1)
		}
		fmt.Println("wrote assets/demo.gif and assets/palettes.png")
		return
	}
	if *selftest {
		if err := selftestAll(); err != nil {
			fmt.Fprintln(os.Stderr, "selftest failed:", err)
			os.Exit(1)
		}
		fmt.Println("selftest ok: effects and overlay frames")
		return
	}
	if *scale != 0 && (*scale < 0.7 || *scale > 1.5) {
		fmt.Fprintln(os.Stderr, "ripple: -scale must be between 0.7 and 1.5 (0 uses your saved size)")
		os.Exit(2)
	}

	if err := runOverlay(version, options{Scale: *scale, Skin: *skinKey}); err != nil {
		fmt.Fprintln(os.Stderr, "ripple:", err)
		os.Exit(1)
	}
}

func writeAssets(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := fx.WriteDemoGIF(filepath.Join(dir, "demo.gif"), 0); err != nil {
		return err
	}
	return fx.WriteSheet(filepath.Join(dir, "palettes.png"))
}

func selftestAll() error {
	m := fx.NewModel(1)
	m.Spawn(500, 400)
	p := m.Pose(fx.Point{}, 100)
	if len(p.Ripples) == 0 || len(p.Sparks) == 0 {
		return fmt.Errorf("spawn made nothing to draw")
	}
	for i := 0; i < 240; i++ {
		m.Update(1.0/30, fx.Input{})
	}
	if !m.Idle() {
		return fmt.Errorf("effects did not expire")
	}
	for _, s := range fx.Skins {
		c := fx.NewCanvas(160, 160, 2)
		m.Spawn(80, 80)
		fx.Draw(c, s, m.Pose(fx.Point{}, 100), 0, 0, 100)
		img := c.Downsample()
		opaque := 0
		for i := 3; i < len(img.Pix); i += 4 {
			if img.Pix[i] > 0 {
				opaque++
			}
		}
		if opaque < 50 {
			return fmt.Errorf("theme %s drew almost nothing", s.Key)
		}
	}
	return selftestOverlay()
}
