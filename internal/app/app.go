package app

import (
	"os"
	"strings"

	"envman/internal/application"
	"envman/internal/environment"
	"envman/internal/storage"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type App struct {
	win     *mygo.Window
	env     environment.Backend
	store   *storage.Store
	service *application.Service

	scope    *ui.Signal[Scope]
	filter   *ui.Signal[ViewFilter]
	query    *ui.Signal[string]
	sortDesc *ui.Signal[bool]

	vars         *ui.Signal[map[Scope][]Variable]
	loadErrors   *ui.Signal[map[Scope]string]
	missingPaths *ui.Signal[map[string]bool]
	admin        *ui.Signal[bool]

	expanded *ui.Set[string]
	checked  *ui.Set[string]

	selUser   *ui.Signal[string]
	selSystem *ui.Signal[string]

	themeMode *ui.Signal[ThemeMode]
	lastDark  bool
	pal       palette
	metrics   metrics

	searchEl ui.Element

	// ctx is the window context the view was made in, and size and bar are
	// its readers, kept for bindings and effects that run outside the window
	// context (as a test setting a signal directly does).
	ctx  *ui.Context
	size ui.Reader[ui.Size]
	bar  ui.Reader[ui.TitleBar]

	sheet sheetState
	batch batchState
	modal modalState

	modalOpen    *ui.Signal[bool]
	modalRev     *ui.Signal[int]
	backupsOpen  *ui.Signal[bool]
	snapshots    *ui.Signal[[]Snapshot]
	snapshotsErr *ui.Signal[string]

	toasts *ui.Signal[[]toastRequest]
}

type toastRequest struct {
	message string
	label   string
	action  func()
	err     bool
}

type modalState struct {
	title     string
	message   string
	confirm   string
	cancel    string
	danger    bool
	icon      *ui.SVG
	onConfirm func()
	onCancel  func()
}

func newAppWith(backend environment.Backend, store *storage.Store) *App {
	a := &App{
		env:          backend,
		store:        store,
		scope:        ui.NewSignal(ScopeUser),
		filter:       ui.NewSignal(ViewAll),
		query:        ui.NewSignal(""),
		sortDesc:     ui.NewSignal(false),
		vars:         ui.NewSignalFunc(map[Scope][]Variable{}, nil),
		loadErrors:   ui.NewSignalFunc(map[Scope]string{}, nil),
		missingPaths: ui.NewSignalFunc(map[string]bool{}, nil),
		admin:        ui.NewSignal(false),
		expanded:     ui.NewSet[string](),
		checked:      ui.NewSet[string](),
		selUser:      ui.NewSignal(""),
		selSystem:    ui.NewSignal(""),
		themeMode:    ui.NewSignal(ThemeSystem),
		modalOpen:    ui.NewSignal(false),
		modalRev:     ui.NewSignal(0),
		backupsOpen:  ui.NewSignal(false),
		snapshots:    ui.NewSignalFunc([]Snapshot(nil), nil),
		snapshotsErr: ui.NewSignal(""),
		toasts:       ui.NewSignalFunc([]toastRequest(nil), nil),
	}
	a.sheet.init()
	a.batch.init()
	a.service = application.New(backend, store)
	settings := a.loadSettings()
	a.themeMode.Set(parseThemeMode(settings.Theme))
	if t := os.Getenv("ENVMAN_THEME"); t != "" {
		a.themeMode.Set(parseThemeMode(t))
	}
	a.admin.Set(a.env.Elevated())
	if v := os.Getenv("ENVMAN_ADMIN"); v == "0" {
		a.admin.Set(false)
	} else if v == "1" {
		a.admin.Set(true)
	}

	var applied *PendingEdits

	p, pendingErr := a.store.ReadPending()
	if pendingErr != nil {
		a.toast("读取待应用更改失败：" + pendingErr.Error())
		a.setToastError()
	} else if p != nil && a.env.Elevated() {
		// Consume the command before writing, so failures cannot silently replay on restart.
		if claimed, err := a.store.ClaimPending(); err != nil {
			a.toast("无法领取待应用更改，未写入：" + err.Error())
			a.setToastError()
		} else {
			result, err := a.service.Apply(application.Change{Scope: p.Scope, Before: p.Before, Desired: p.Variables, Note: "提权后应用更改前备份"})
			if err != nil {
				if result.Snapshot.ID != "" {
					a.handleApplyFailure(p.Scope, result.Snapshot, err)
				} else {
					a.toast(err.Error())
					a.setToastError()
				}
			} else {
				if err := a.store.CompletePending(claimed); err != nil {
					a.toast("更改已应用，但无法清理恢复文件：" + err.Error())
				}
				applied = p
			}
		}
	}

	a.reload()
	a.expand(ScopeUser, "Path")
	if applied != nil {
		a.scope.Set(applied.Scope)
		if applied.Note != "" {
			a.toast(applied.Note)
		} else {
			a.toast("已应用系统变量更改")
		}
		if applied.Focus != "" {
			a.expand(applied.Scope, applied.Focus)
			a.focusName(applied.Scope, applied.Focus)
		}
	}
	return a
}

// setToastError marks the latest queued toast as an error.
func (a *App) setToastError() {
	q := a.toasts.Peek()
	if len(q) == 0 {
		return
	}
	q = append([]toastRequest(nil), q...)
	q[len(q)-1].err = true
	a.toasts.Set(q)
}

func (a *App) reload() {
	vars := make(map[Scope][]Variable)
	old := a.vars.Peek()
	for k, v := range old {
		vars[k] = v
	}
	errs := make(map[Scope]string)
	for _, scope := range []Scope{ScopeUser, ScopeSystem} {
		loaded, err := a.env.Load(scope)
		if err != nil {
			errs[scope] = environment.DescribeError(scope, err)
			continue
		}
		vars[scope] = loaded
	}
	a.vars.Set(vars)
	a.loadErrors.Set(errs)
	a.scanMissingPaths(vars, statPath)
	snapshots, err := a.store.LoadSnapshots()
	if err != nil {
		a.snapshotsErr.Set(err.Error())
	} else {
		a.snapshots.Set(snapshots)
		a.snapshotsErr.Set("")
	}
}

type themeSpec struct {
	mode     ThemeMode
	contrast bool
	scale    float32
}

type themeKey struct {
	dark     bool
	contrast bool
	scale    float32
}

func (a *App) view() {
	c := ui.Current()
	a.ctx = c
	a.size = c.Size()
	a.bar = c.TitleBar()
	a.shortcuts()

	ui.Watch(func() themeSpec {
		prefs := a.ctx.Preferences()
		return themeSpec{
			mode:     a.themeMode.Get(),
			contrast: prefs.HighContrast,
			scale:    prefs.TextScale,
		}
	}, func(spec, _ themeSpec) {
		switch spec.mode {
		case ThemeLight:
			t, _, _ := a.buildThemeForDark(false)
			c.SetTheme(t)
		case ThemeDark:
			t, _, _ := a.buildThemeForDark(true)
			c.SetTheme(t)
		default:
			light, _, _ := a.buildThemeForDark(false)
			dark, _, _ := a.buildThemeForDark(true)
			c.SetThemes(light, dark)
		}
	})

	ui.DynamicOn(func() themeKey {
		prefs := a.ctx.Preferences()
		return themeKey{
			dark:     a.ctx.Theme().Dark,
			contrast: prefs.HighContrast,
			scale:    prefs.TextScale,
		}
	}, func(k themeKey) {
		p, m := a.buildAppearance(k.dark, ui.Preferences{HighContrast: k.contrast, TextScale: k.scale})
		a.pal = p
		a.metrics = m
		a.lastDark = k.dark

		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(p.window)).Children(func() {
			a.titlebar()
			ui.DynamicOn(func() bool { return a.batch.open.Get() }, func(open bool) {
				if open {
					a.batchView()
				} else {
					a.mainView()
				}
			})
		})
		ui.Show(a.sheet.open, a.sheetView)
		ui.Show(a.backupsOpen, a.backupsView)
		a.modalHost()
	})

	a.toastHost(c)
}

func (a *App) modalHost() {
	ui.DynamicOn(func() modalKey {
		return modalKey{open: a.modalOpen.Get(), rev: a.modalRev.Get()}
	}, func(k modalKey) {
		if k.open {
			a.modalView()
		}
	})
}

type modalKey struct {
	open bool
	rev  int
}

// toastHost shows queued toasts as the queue grows. A Watch's apply may show
// them, as it is where changes are allowed outside the view.
func (a *App) toastHost(c *ui.Context) {
	ui.WatchFunc(
		func() []toastRequest { return a.toasts.Get() },
		func(queue, prev []toastRequest) {
			start := len(prev)
			if start > len(queue) {
				start = len(queue)
			}
			for _, req := range queue[start:] {
				switch {
				case req.label != "":
					c.ToastAction(req.message, req.label, req.action)
				case req.err:
					c.AddToast(ui.Toast{Title: req.message, Type: "error", Timeout: 6_000_000_000})
				default:
					c.Toast(req.message)
				}
			}
		},
		nil,
	)
}

func (a *App) toast(msg string) {
	a.toasts.Update(func(q []toastRequest) []toastRequest {
		return append(q, toastRequest{message: msg})
	})
}

func (a *App) undoToast(msg string, action func()) {
	a.undoActionToast(msg, "撤销", action)
}

func (a *App) undoActionToast(msg, label string, action func()) {
	a.toasts.Update(func(q []toastRequest) []toastRequest {
		return append(q, toastRequest{message: msg, label: label, action: action})
	})
}

func (a *App) mainInteractive() bool {
	return !a.sheet.open.Get() && !a.batch.open.Get() && !a.modalOpen.Get() && !a.backupsOpen.Get()
}

func (a *App) shortcuts() {
	ui.Shortcut(ui.Cmd, ui.KeyK, func() {
		if a.mainInteractive() {
			a.searchEl.Focus()
		}
	})
	ui.Shortcut(ui.Cmd, ui.KeyN, func() {
		if a.mainInteractive() {
			a.openCreate("")
		}
	})
	ui.Shortcut(ui.Cmd, ui.KeyE, func() {
		if a.mainInteractive() {
			a.openBatch("")
		}
	})
	// The sheet and batch pages handle Escape themselves.
	ui.Shortcut(0, ui.KeySlash, func() {
		if a.mainInteractive() {
			a.searchEl.Focus()
		}
	})
}

func (a *App) switchScope(scope Scope) {
	if a.scope.Get() == scope {
		return
	}
	a.scope.Set(scope)
	a.clearChecked()
	a.setFocus(-1)
	a.sheet.closeNow()
	a.batch.closeNow()
}

func (a *App) switchView(v ViewFilter) {
	if a.filter.Get() == v {
		return
	}
	a.filter.Set(v)
	a.clearChecked()
	a.setFocus(-1)
	if v == ViewPath {
		for _, item := range a.variables(a.scope.Get()) {
			if strings.EqualFold(item.Name, "Path") {
				a.expand(a.scope.Get(), item.Name)
				break
			}
		}
	}
}

func scopeSubtitle(scope Scope, admin bool) string {
	if scope == ScopeUser {
		return "仅影响当前用户 · 新终端生效"
	}
	if admin {
		return "影响所有用户 · 管理员模式"
	}
	return "影响所有用户 · 需要管理员权限才能修改"
}
