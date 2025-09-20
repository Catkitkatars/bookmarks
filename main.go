package main

import "fmt"

func main() {
	appName := "Приложение для закладок"
	app := NewApp(appName, Menu)
	app.Run()
}

var exit int

type App struct {
	name string
	menu []MenuItem
}

func NewApp(name string, menu []MenuItem) App {
	return App{
		name: name,
		menu: menu,
	}
}

func (a *App) Run() {
	a.ShowName()
	for {
		a.ShowMenu()
		var variant int
		fmt.Scan(&variant)
		if variant == exit {
			return
		}
		menuitem, err := a.SelectMenuItem(variant)

		if err != nil {
			fmt.Println(err)
			continue
		}

		fmt.Println("Вы выбрали - " + menuitem.name)

		menuitem.action()
	}
}

func (a *App) ShowName() {
	fmt.Println(a.name)
}

func (a *App) ShowMenu() {
	fmt.Println("Выберите интересующий пункт меню:")
	for _, menu := range a.menu {
		fmt.Println(menu.name)
	}
	exit = len(Menu) + 1
	fmt.Printf("%d. Выход\n", exit)
}

func (a *App) SelectMenuItem(variant int) (MenuItem, error) {
	normalizeVariant := variant - 1

	if normalizeVariant < 0 || normalizeVariant >= len(a.menu) {
		return MenuItem{}, fmt.Errorf("Выбран некорректный пункт меню...")
	}
	return a.menu[normalizeVariant], nil
}
