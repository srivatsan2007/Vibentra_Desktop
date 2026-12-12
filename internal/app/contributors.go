package app

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/srivatsan2007/Vibentra_Desktop/internal/m3"
)

const contributorsURL = "https://api.github.com/repos/srivatsan2007/Vibentra_Desktop/contributors?per_page=100"

type contributor struct {
	Login         string `json:"login"`
	Avatar        string `json:"avatar_url"`
	Contributions int    `json:"contributions"`
}

type contributorsState struct {
	load   task
	loaded bool
	list   []contributor
	err    string
}

func (a *app) loadContributors() {
	s := &a.contributors
	if s.loaded || s.load.busy() {
		return
	}
	s.loaded = true
	httpClient := &http.Client{Timeout: 15 * time.Second}
	startTask(a, &s.load, noTimeout, func(ctx context.Context) ([]contributor, error) {
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, contributorsURL, nil)
		if err != nil {
			return nil, err
		}
		request.Header.Set("Accept", "application/vnd.github+json")
		response, err := httpClient.Do(request)
		if err != nil {
			return nil, err
		}
		defer response.Body.Close()
		if response.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("github answered HTTP %d", response.StatusCode)
		}
		body, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
		if err != nil {
			return nil, err
		}
		var list []contributor
		if err := json.Unmarshal(body, &list); err != nil {
			return nil, err
		}
		return list, nil
	}, func(list []contributor, err error) {
		if err != nil {
			s.err = "Could not load the contributors. Try again later."
			s.loaded = false
			return
		}
		s.list, s.err = list, ""
	})
}

func (a *app) contributorsCard(c *ui.Context) {
	sc := m3.Of(c).Scheme
	a.loadContributors()
	s := &a.contributors
	a.settingsCard(c, "Contributors", m3.IconPerson, func() {
		switch {
		case s.load.busy():
			ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
				m3.LoadingIndicator(c, 24, false)
				m3.Text(c, m3.BodyMedium, "Loading contributors...").TextColor(sc.OnSurfaceVariant)
			})
		case s.err != "":
			m3.Text(c, m3.BodyMedium, s.err).TextColor(sc.Error)
		case len(s.list) == 0:
			m3.Text(c, m3.BodyMedium, "No contributors listed yet.").TextColor(sc.OnSurfaceVariant)
		default:
			ui.Row(c).Gap(8).Wrap().Children(func() {
				for _, person := range s.list {
					a.contributorChip(c, person)
				}
			})
		}
	})
}

func (a *app) contributorChip(c *ui.Context, person contributor) {
	sc := m3.Of(c).Scheme
	chip := ui.ButtonBase(c.Key("contributor-"+person.Login)).Row().Gap(8).Height(40).Padding(4, 12, 4, 4).
		Radius(m3.Full).AlignItems(ui.Center).Cursor(ui.CursorPointer).Label(person.Login).
		Tooltip(person.Login + " · " + strconv.Itoa(person.Contributions) + " commits")
	chip.Background(m3.StateFill(sc.SurfaceContainerHigh, sc.OnSurface, chip.Hovered(), chip.Pressed(), chip.FocusVisible()))
	chip.Children(func() {
		if person.Avatar != "" {
			a.art(c, person.Avatar, 64, 28, m3.Full)
		}
		m3.Text(c, m3.LabelMedium, person.Login).TextColor(sc.OnSurface).SingleLine()
		m3.Text(c, m3.LabelSmall, strconv.Itoa(person.Contributions)).TextColor(sc.OnSurfaceVariant)
	})
	if chip.Clicked() {
		if err := a.openURL("https://github.com/" + person.Login); err != nil {
			a.notice = "Could not open the GitHub profile"
		}
	}
}
