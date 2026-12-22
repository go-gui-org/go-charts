package chart

import (
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

// Since go-gui v0.102.0, OnHover receives shape-local pointer coordinates. A chart that
// still subtracts the shape origin puts the hover point off by that origin, so each
// handler must store the event point unchanged.
func TestHoverUsesShapeLocalCoords(t *testing.T) {
	heat, gauge, pie := &heatmapView{}, &gaugeView{}, &pieView{}
	radar, tree, sankey := &radarView{}, &treemapView{}, &sankeyView{}
	funnel, spark := &funnelView{}, &sparklineView{}
	xy := &xyBase{base: &BaseCfg{}, interaction: &InteractionCfg{}}

	cases := []struct {
		name  string
		hover func(gui.EventCtx)
		px    *float32
		py    *float32
	}{
		{"xy", xy.internalHover, &xy.hoverPx, &xy.hoverPy},
		{"heatmap", heat.internalHover, &heat.hoverPx, &heat.hoverPy},
		{"gauge", gauge.internalHover, &gauge.hoverPx, &gauge.hoverPy},
		{"pie", pie.internalHover, &pie.hoverPx, &pie.hoverPy},
		{"radar", radar.internalHover, &radar.hoverPx, &radar.hoverPy},
		{"treemap", tree.internalHover, &tree.hoverPx, &tree.hoverPy},
		{"sankey", sankey.internalHover, &sankey.hoverPx, &sankey.hoverPy},
		{"funnel", funnel.internalHover, &funnel.hoverPx, &funnel.hoverPy},
		{"sparkline", spark.internalHover, &spark.hoverPx, &spark.hoverPy},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// A shape away from the window origin, so a second subtraction shows.
			layout := &gui.Layout{Shape: &gui.Shape{X: 100, Y: 50, Width: 300, Height: 200}}
			tc.hover(gui.EventCtx{
				Layout: layout,
				Event:  &gui.Event{MouseX: 40, MouseY: 30},
				Window: &gui.Window{},
			})
			if *tc.px != 40 || *tc.py != 30 {
				t.Errorf("hover point = (%v, %v), want (40, 30)", *tc.px, *tc.py)
			}
		})
	}
}
