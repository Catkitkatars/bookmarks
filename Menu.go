package main

type MenuItem struct {
	name   string
	action func()
}

var bookmarks *Bookmarks = NewBookmarks()

var Menu = []MenuItem{
	{
		name:   "1. Посмотреть закладки",
		action: bookmarks.Print,
	},
	{
		name:   "2. Добавить закладку",
		action: bookmarks.Add,
	},
	{
		name:   "3. Удалить закладку",
		action: bookmarks.Remove,
	},
}
