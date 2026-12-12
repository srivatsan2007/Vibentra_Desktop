package app

import (
	"context"
	"log"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/srivatsan2007/Vibentra_Desktop/internal/m3"
	"github.com/srivatsan2007/Vibentra_Desktop/internal/report"
)

func (a *app) updatesCard(c *ui.Context) {
	a.settingsCard(c, "Updates", m3.IconRefresh, func() {
		version := currentAppVersion()
		ui.Column(c).Gap(12).Children(func() {
			ui.Row(c).Gap(16).AlignItems(ui.Center).Children(func() {
				settingLabel(c, "Vibentra "+version, a.updateSubtitle()).Grow(1)
				label := "Check for updates"
				if a.updates.check.busy() {
					label = "Checking…"
				}
				if m3.Button(c, m3.ButtonSpec{
					Label: label, Kind: m3.Tonal, Size: m3.Small40, Disabled: a.updates.check.busy(), Key: "check-updates",
				}).Clicked() {
					a.checkForUpdates(true)
				}
			})
			ui.Row(c).Gap(16).AlignItems(ui.Center).Children(func() {
				settingLabel(c, "Check automatically", "Check GitHub releases for a new version once a day.").Grow(1)
				on := a.autoCheckUpdatesOn()
				if m3.Switch(c, &on, "Check automatically").Changed() {
					a.setAutoCheckUpdates(on)
				}
			})
		})
	})
}

func (a *app) updateSubtitle() string {
	if a.updates.available != "" {
		return "Vibentra " + a.updates.available + " is available."
	}
	if !a.updates.lastChecked.IsZero() {
		return "Last checked " + a.updates.lastChecked.Format("Jan 2, 15:04") + "."
	}
	return "Checks version tags from GitHub releases."
}

type developerLink struct {
	key, title, subtitle, target string
}

var developerLinks = []developerLink{
	{key: "portfolio", title: "Developer Portfolio", subtitle: "srivatsan-portfolio.vercel.app", target: "https://srivatsan-portfolio.vercel.app/"},
	{key: "github", title: "Project GitHub", subtitle: "github.com/srivatsan2007/Vibentra_Desktop", target: "https://github.com/srivatsan2007/Vibentra_Desktop"},
}

var developerReleases = []developerLink{
	{key: "mobile", title: "Vibentra mobile app", subtitle: "vibentra-rgaq.vercel.app", target: "https://vibentra-rgaq.vercel.app/"},
	{key: "videntra", title: "Videntra YouTube video client", subtitle: "videntralandingpage.vercel.app", target: "https://videntralandingpage.vercel.app/"},
	{key: "desktop", title: "Vibentra desktop app", subtitle: "github.com/srivatsan2007/Vibentra_Desktop/releases", target: "https://github.com/srivatsan2007/Vibentra_Desktop/releases"},
}

func (a *app) developerCard(c *ui.Context) {
	sc := m3.Of(c).Scheme
	a.settingsCard(c, "Developer's section", m3.IconPerson, func() {
		settingLabel(c, "SRIVATSAN R", "Developer · Birthday: 10th December")
		settingLabel(c, "About the app", "Vibentra Desktop ("+currentAppVersion()+") — A lightweight native desktop music player for YouTube Music built in Go.")
		renderDeveloperLinks := func(items []developerLink) {
			ui.Column(c).Gap(2).Children(func() {
				for i, item := range items {
					if i > 0 {
						ui.Box(c).Height(1).FillWidth().Background(sc.OutlineVariant.Alpha(0.12))
					}
					ui.Row(c).Gap(16).AlignItems(ui.Center).Padding(8, 0).Children(func() {
						settingLabel(c, item.title, item.subtitle).Grow(1).MinWidth(0)
						if m3.Button(c, m3.ButtonSpec{Label: "Visit", Kind: m3.Tonal, Size: m3.Small40, Key: "dev-visit-" + item.key}).Clicked() {
							a.openDeveloperURL(item.title, item.target)
						}
					})
				}
			})
		}
		renderDeveloperLinks(developerLinks)
		ui.Box(c).Height(1).FillWidth().Background(sc.OutlineVariant.Alpha(0.18))
		m3.EmphasizedText(c, m3.TitleSmall, "Other releases by the developer").TextColor(sc.OnSurface)
		renderDeveloperLinks(developerReleases)
	})
}

func (a *app) openDeveloperURL(name, link string) {
	spawn(a, func() error { return a.openURL(link) }, func(err error) {
		if err != nil {
			a.notice = "Could not open " + name + ": " + err.Error()
		}
	})
}

func isDeveloperBirthday(t time.Time) bool {
	return t.Month() == time.December && t.Day() == 10
}

func (a *app) checkDeveloperBirthday() {
	if a.birthdayChecked {
		return
	}
	a.birthdayChecked = true
	now := time.Now
	if a.now != nil {
		now = a.now
	}
	if isDeveloperBirthday(now()) {
		a.birthdayDialogOpen = true
	}
}

func (a *app) birthdayDialog(c *ui.Context) {
	sc := m3.Of(c).Scheme
	m3.Dialog(c, &a.birthdayDialogOpen, 420, func() {
		ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Size(36, 36).Radius(m3.Full).Background(sc.PrimaryContainer).Center().Children(func() {
				ui.Icon(c, m3.IconAutoAwesome).FontSize(20).TextColor(sc.OnPrimaryContainer)
			})
			m3.EmphasizedText(c, m3.HeadlineSmall, "Happy Birthday, SRIVATSAN R!").TextColor(sc.OnSurface)
		})
		m3.Text(c, m3.BodyMedium, "Today is 10th December — wishing a very Happy Birthday to Vibentra's developer, SRIVATSAN R! Thank you for building Vibentra.").TextColor(sc.OnSurfaceVariant).LineHeight(1.45)
		ui.Row(c).FillWidth().Justify(ui.End).Gap(8).Children(func() {
			if m3.Button(c, m3.ButtonSpec{Label: "Visit Portfolio", Kind: m3.TextOnly, Key: "birthday-portfolio"}).Clicked() {
				a.birthdayDialogOpen = false
				a.openDeveloperURL("Developer Portfolio", "https://srivatsan-portfolio.vercel.app/")
			}
			if m3.Button(c, m3.ButtonSpec{Label: "Celebrate!", Kind: m3.Filled, Key: "birthday-celebrate"}).Clicked() {
				a.birthdayDialogOpen = false
			}
		})
	})
}

func (a *app) loadToolVersions() {
	if a.toolsLoaded || a.toolsLookup.busy() {
		return
	}
	version := mygo.App.Version()
	startTask(a, &a.toolsLookup, reportTimeout, func(ctx context.Context) (report.Info, error) {
		return a.collectInfo(ctx, version), nil
	}, func(info report.Info, _ error) {
		a.tools, a.toolsLoaded = info, true
	})
}

func (a *app) toolsCard(c *ui.Context) {
	a.settingsCard(c, "Playback tools", m3.IconSettings, func() {
		yt, ff := "Looking up…", "Looking up…"
		if a.toolsLoaded {
			yt, ff = a.tools.YtDlp, a.tools.FFmpeg
		}
		settingLabel(c, "yt-dlp "+yt, "Finds the audio of each track. The full build includes it; the minimal build uses PATH and needs Node.js or Bun.")
		settingLabel(c, "ffmpeg "+ff, "Decodes audio for playback. The full build includes it; the minimal build uses the version on PATH.")
	})
}

const reportTimeout = 15 * time.Second

func (a *app) reportCard(c *ui.Context) {
	sc := m3.Of(c).Scheme
	a.settingsCard(c, "Support", m3.IconError, func() {
		ui.Row(c).Gap(16).AlignItems(ui.Center).Children(func() {
			settingLabel(c, "Something not working?", "Open a new issue on GitHub with the Vibentra, system, yt-dlp and ffmpeg versions filled in. Nothing about your account or listening is included.").Grow(1)
			spec := m3.ButtonSpec{Label: "Report a problem", Kind: m3.Tonal, Size: m3.Small40, Key: "report-problem"}
			if a.report.busy() {
				spec.Disabled = true
			}
			if m3.Button(c, spec).Clicked() {
				a.reportProblem()
			}
		})
		if a.reportError != "" {
			m3.Text(c, m3.BodyMedium, a.reportError).TextColor(sc.Error).MaxLines(3)
		}
	})
}

func (a *app) reportProblem() {
	a.reportError = ""
	version := mygo.App.Version()
	startTask(a, &a.report, reportTimeout, func(ctx context.Context) (string, error) {
		return a.collectInfo(ctx, version).URL(), nil
	}, func(link string, err error) {
		if err == nil {
			err = a.openURL(link)
		}
		if err != nil {
			log.Printf("report: %v", err)
			a.reportError = "Could not open the browser: " + err.Error()
		}
	})
}

func (a *app) logsCard(c *ui.Context) {
	a.settingsCard(c, "Logs", m3.IconFolder, func() {
		ui.Row(c).Gap(16).AlignItems(ui.Center).Children(func() {
			body := "Vibentra keeps a log of what it does and what goes wrong, with no passwords or cookies in it."
			if a.logsDir == "" {
				body = "Vibentra could not open its log file, so nothing is being logged."
			}
			settingLabel(c, "Log files", body).Grow(1)
			if m3.Button(c, m3.ButtonSpec{Label: "Open logs folder", Kind: m3.Tonal, Size: m3.Small40, Disabled: a.logsDir == "", Key: "open-logs"}).Clicked() {
				a.openLogs()
			}
		})
	})
}

func (a *app) openLogs() {
	dir := a.logsDir
	if dir == "" {
		return
	}
	spawn(a, func() error { return a.openPath(dir) }, func(err error) {
		if err != nil {
			a.notice = "Could not open the logs folder: " + err.Error()
		}
	})
}
