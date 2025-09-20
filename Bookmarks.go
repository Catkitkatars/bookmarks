package main

import "fmt"

type Bookmarks struct {
	list []Bookmark
}

func NewBookmarks() *Bookmarks {
	return &Bookmarks{list: make([]Bookmark, 0)}
}

func (bs *Bookmarks) Print() {
	if len(bs.list) > 0 {
		for _, b := range bs.list {
			b.View()
		}
	} else {
		fmt.Println("== Закладок нет ==")
	}
}

func (bs *Bookmarks) Add() {
	var n string
	var l string
	fmt.Println("Введите название закладки:")
	fmt.Scanln(&n)
	fmt.Println("Введите ссылку:")
	fmt.Scanln(&l)
	b := NewBookmark(n, l)
	bs.list = append(bs.list, *b)
	fmt.Println("Готово")
}

func (bs *Bookmarks) Remove() {
	var t string
	fmt.Println("Введите название закладки:")
	var f = "!!!Такой закладки нет"
	fmt.Scanln(&t)
	for i, b := range bs.list {
		if b.title == t {
			bs.list = append(bs.list[:i], bs.list[i+1:]...)
			f = "Закладка успешно удалена"
		}
	}
	fmt.Println(f)
}

type Bookmark struct {
	title string
	link  string
}

func NewBookmark(title, link string) *Bookmark {
	return &Bookmark{title, link}
}

func (b *Bookmark) View() {
	fmt.Printf("Назвние: %s, ссылка:  %s\n", b.title, b.link)
}
