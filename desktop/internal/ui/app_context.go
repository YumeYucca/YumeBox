package ui

import mgo "github.com/egoist/mygo/ui"

var appCtx *mgo.Context

func appView(view func()) *mgo.Content {
	return mgo.View(func(c *mgo.Context) {
		appCtx = c
		view()
	})
}
