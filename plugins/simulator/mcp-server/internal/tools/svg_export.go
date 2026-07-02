package tools

import (
	"fmt"
	"os/exec"
)

// rasterizeSVG converts an uploaded SVG to PNG using the system rsvg-convert,
// naming the output after the actor title.
func rasterizeSVG(actorTitle, svgPath string) (string, error) {
	out := fmt.Sprintf("/tmp/%s.png", actorTitle)
	cmd := exec.Command("bash", "-c", "rsvg-convert '"+svgPath+"' -o '"+out+"'")
	if b, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("rasterize failed: %s: %w", string(b), err)
	}
	return out, nil
}
