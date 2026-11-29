package exitbanner

import (
	"strings"
	"testing"

	"github.com/charmbracelet/crush/internal/config"
	"github.com/charmbracelet/crush/internal/ui/styles"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/require"
)

var testStyles = styles.CharmtonePantera()

func TestRenderPrintsOnlyLogo(t *testing.T) {
	t.Parallel()

	banners := []config.ExitBanner{
		config.ExitBannerNone,
		config.ExitBannerCompact,
		config.ExitBannerDefault,
		config.ExitBanner("wat"),
		"",
	}
	for _, banner := range banners {
		t.Run(string(banner), func(t *testing.T) {
			t.Parallel()

			got := Render(&testStyles, banner, nil, 100)
			require.NotEmpty(t, got)
			plain := ansi.Strip(got)
			require.Contains(t, plain, "Charm")
			require.NotContains(t, plain, "Session")
			require.NotContains(t, plain, "Continue")
			require.NotContains(t, plain, "Thanks for using Crush!")
		})
	}
}

func TestRenderFitsTheGivenWidth(t *testing.T) {
	t.Parallel()

	for _, width := range []int{40, 80, 200} {
		got := Render(&testStyles, config.ExitBannerDefault, nil, width)
		for _, line := range strings.Split(got, "\n") {
			require.LessOrEqual(t, ansi.StringWidth(line), width,
				"banner overflows width %d: %q", width, line)
		}
	}
}

func TestRenderNonPositiveWidthUsesFallback(t *testing.T) {
	t.Parallel()

	got := Render(&testStyles, config.ExitBannerDefault, nil, 0)
	for _, line := range strings.Split(got, "\n") {
		require.LessOrEqual(t, ansi.StringWidth(line), FallbackWidth)
	}
}

func TestRenderUsesActiveTheme(t *testing.T) {
	t.Parallel()

	theme, err := styles.HostThemeStyles("", map[string]string{
		"primary": "#12ab34", "secondary": "#56cd78", "fg_base": "#9aefbc",
	}, nil)
	require.NoError(t, err)

	got := Render(&theme, config.ExitBannerDefault, nil, 100)
	require.Contains(t, got, "38;2;86;205;120m")
	require.NotContains(t, got, "Thanks for using Crush!")
}
