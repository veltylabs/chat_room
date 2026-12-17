package ui

import (
	chatroom "github.com/veltylabs/chat_room"
	"webtyp.com/layout/crudview"
	"webtyp.com/model"
	"webtyp.com/router"
	"webtyp.com/time"
	"webtyp.com/view"
)

func Screens(caller router.Caller, zone time.Zone, ids model.IDGenerator, tenantID string, opts ...Option) []view.Screen {
	chatMain, chatAside, _ := NewChatCards(caller, zone, tenantID, opts...)

	o := &options{}
	for _, opt := range opts {
		opt(o)
	}
	crudView, _ := crudview.New(crudview.Config{
		ParentID:  GroupsID + ".list",
		Presenter: chatroom.NewGroupView(caller),
		IDs:       ids,
		Can:       o.can,
	})
	groups := crudView.Cards()
	mTab := newMembersTab(caller, tenantID)

	return []view.Screen{
		{
			ID:            ID,
			Label:         DefaultLabel,
			Icon:          string(Icon(ID)),
			PrimaryCard:   chatMain,
			SecondaryCard: chatAside,
			Permission:    model.ResourceOf(&chatroom.RoomModel),
			Help:          "Internal chat",
		},
		{
			ID:    GroupsID,
			Label: GroupsLabel,
			Icon:  string(Icon(GroupsID)),
			Help:  "Groups and their members",
			Children: []view.Screen{
				{
					ID:            GroupsID + ".list",
					Label:         "Groups",
					Icon:          string(Icon(GroupsID)),
					PrimaryCard:   groups.PrimaryCard,
					SecondaryCard: groups.SecondaryCard,
					Focus:         groups.Focus,
					Permission:    model.ResourceOf(&chatroom.RoomModel),
					Help:          "Create, rename and delete chat groups",
				},
				{
					ID:          GroupsID + ".members",
					Label:       "Members",
					Icon:        string(Icon(GroupsID)),
					PrimaryCard: mTab,
					Permission:  model.ResourceOf(&chatroom.RoomModel),
					Help:        "Add and remove the people in a group",
				},
			},
		},
	}
}
