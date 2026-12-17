package ui

import (
	chatroom "github.com/veltylabs/chat_room"
	"webtyp.com/components/countbadge"
	"webtyp.com/dom"
	"webtyp.com/events"
	"webtyp.com/layout/chatview"
	"webtyp.com/model"
	"webtyp.com/router"
	"webtyp.com/svg"
	"webtyp.com/time"
	"webtyp.com/view"
)

type options struct {
	label  string
	sub    events.Subscriber
	userID string
	can    func(model.Resource, model.Action) bool
}

type Option func(*options)

func WithLabel(label string) Option {
	return func(o *options) {
		o.label = label
	}
}

func WithInbox(sub events.Subscriber, userID string) Option {
	return func(o *options) {
		o.sub = sub
		o.userID = userID
	}
}

// WithPermissions dice qué puede hacer la persona que entró (view.BrowserDeps.Can): la lista de grupos ofrece solo
// esas acciones. Sin ella no se ofrece crear, editar ni borrar grupos.
//
// Ejemplo: ui.Screens(d.Caller, d.Zone, d.IDs, tenantID, ui.WithPermissions(d.Can))
func WithPermissions(can func(model.Resource, model.Action) bool) Option {
	return func(o *options) {
		o.can = can
	}
}

// NewChatCards arma el chat en las dos tarjetas que dibuja la app: la conversación en la principal y la bandeja
// con las personas en la lateral. La principal también lleva el contador de no leídos y el latido que refresca
// quién está conectado.
//
// Ejemplo: main, aside, err := NewChatCards(caller, zone, tenantID)
func NewChatCards(caller router.Caller, zone time.Zone, tenantID string, opts ...Option) (dom.Component, view.SecondaryCard, error) {
	o := &options{
		label: DefaultLabel,
	}
	for _, opt := range opts {
		opt(o)
	}

	v, err := chatview.New(chatview.Config{
		Source:        &source{caller: caller, zone: zone, tenantID: tenantID, userID: o.userID},
		MaxBodyLength: chatroom.MaxBodyLength,
	})
	if err != nil {
		return nil, view.SecondaryCard{}, err
	}

	count, visible := v.Unread()
	badge := &countbadge.CountBadge{Count: count, Visible: visible}

	m := &chatModule{
		id:    ID,
		label: o.label,
		view:  v,
		badge: badge,
	}

	m.screen = &screen{
		m: m,
	}

	if o.sub != nil && o.userID != "" {
		o.sub.Subscribe(chatroom.InboxTopic(o.userID), func(events.Event) {
			m.onPush()
		})
	}

	return m.screen, v.Cards().SecondaryCard, nil
}

type chatModule struct {
	id, label  string
	view       *chatview.ChatView
	screen     *screen
	badge      *countbadge.CountBadge
	lastUnread string
}

func (m *chatModule) ModelName() string             { return m.id }
func (m *chatModule) Label() string                 { return m.label }
func (m *chatModule) Icon() svg.Icon                { return Icon(m.id) }
func (m *chatModule) Activate()                     { m.onPush() }
func (m *chatModule) Badge() *countbadge.CountBadge { return m.badge }

func (m *chatModule) onPush() {
	m.view.Refresh()
	m.checkUnread()
}

func (m *chatModule) checkUnread() {
	if m.badge == nil || m.badge.Count == nil {
		return
	}
	now := m.badge.Count.Get()
	m.lastUnread = now
}

type screen struct {
	dom.Element
	m     *chatModule
	timer time.Timer
}

// Render pone la conversación en la tarjeta principal sin caja propia: la tarjeta la dibuja la app. Un <slot>
// fuera de un shadow tree no ocupa lugar (display: contents).
func (s *screen) Render() *dom.Element {
	return dom.NewElement(noBoxTag).Child(s.m.view)
}

// noBoxTag envuelve sin dibujar caja.
const noBoxTag = "slot"

func (s *screen) Badge() *countbadge.CountBadge {
	return s.m.Badge()
}

func (s *screen) Init(ctx dom.Ctx) {
	s.tick()
	if ctx != nil {
		ctx.OnCleanup(func() {
			if s.timer != nil {
				s.timer.Stop()
			}
		})
	}
}

func (s *screen) tick() {
	s.m.view.RefreshPeople()
	s.m.checkUnread()
	s.timer, _ = dom.AfterFunc(chatroom.HeartbeatIntervalSeconds*1000, s.tick)
}
