// Package exitbanner 渲染应用退出后的 banner。
package exitbanner

import (
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/crush/internal/config"
	"github.com/charmbracelet/crush/internal/session"
	"github.com/charmbracelet/crush/internal/ui/logo"
	"github.com/charmbracelet/crush/internal/ui/styles"
	"github.com/charmbracelet/crush/internal/version"
)

// FallbackWidth 是 stdout 不是终端时使用的宽度，
// 保证输出被管道或捕获时 banner 仍能合理换行。
const FallbackWidth = 80

// Render 渲染退出 banner，只输出应用 logo。
// banner 与 sess 保留参数以兼容调用方，当前退出时不再显示会话恢复提示。
func Render(t *styles.Styles, _ config.ExitBanner, _ *session.Session, width int) string {
	if width <= 0 {
		width = FallbackWidth
	}
	style := lipgloss.NewStyle().Padding(1, 3)
	contentWidth := width - style.GetHorizontalFrameSize()
	return style.Render(logoSection(t, contentWidth))
}

// logoSection 返回 ASCII logo。
func logoSection(t *styles.Styles, contentWidth int) string {
	return logo.Render(t.Logo.GradCanvas, version.Version, true, logo.Opts{
		FieldColor:   t.Logo.FieldColor,
		TitleColorA:  t.Logo.TitleColorA,
		TitleColorB:  t.Logo.TitleColorB,
		CharmColor:   t.Logo.CharmColor,
		VersionColor: t.Logo.VersionColor,
		Hyper:        false,
	})
}
