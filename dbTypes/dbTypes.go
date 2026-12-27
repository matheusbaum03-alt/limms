package dbtypes

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	videohandler "limms/videoHandler"
)

type Meta struct {
	Name       string `json:"name"`
	LastUpdate string `json:"lastUpdate"`
}

func (m *Meta) UpdateTime() {
	m.LastUpdate = time.Now().String()
}

type VideoItem struct {
	Name   string `json:"name"`
	Lenght int    `json:"lenght"`
	Viewed int    `json:"viewed"`
	File   string `json:"file"`
}
type FilmDB struct {
	Meta
	Dir   string      `json:"Dir"`
	Items []VideoItem `json:"items"`
}

func (fdb *FilmDB) ReloadDB() error {
	films, err := os.ReadDir(fdb.Dir)
	if err != nil {
		return err
	}
	has := make(map[string]string)
	for _, filmDir := range films {
		if !filmDir.IsDir() {
			continue
		}
		sub, err := os.ReadDir(filepath.Join(fdb.Dir, filmDir.Name()))
		if err != nil {
			return err
		}
		found := false
		for _, film := range sub {
			switch strings.ToLower(filepath.Ext(filepath.Join(fdb.Dir, filmDir.Name(), film.Name()))) {
			case ".mp4", ".mkv":
				if v, ok := has[filmDir.Name()]; ok {
					fmt.Printf("Warning: Found 2 valid video files in folder error swapping %s for %s\n", v, film.Name())
				}
				found = true
				has[filmDir.Name()] = film.Name()
			}
		}
		if !found {
			has[filmDir.Name()] = "notFound"
		}
	}
	var newItems []VideoItem
	for k, v := range has {
		if v == "notFound" {
			fmt.Printf("Warning: couldnt find file for %s maybe unsuported type valid types are mkv and mp4 with the same names but with extension example: filmDBroot/film/film.mp4 or .mkv check the names or remove the directory\n", k)
			continue
		}
		file := filepath.Join(fdb.Dir, k, v)
		lenght, err := videohandler.VideoDuration(file)
		if err != nil {
			return err
		}
		newItem := VideoItem{
			Name:   k,
			File:   file,
			Lenght: lenght,
			Viewed: 0,
		}
		for _, oldFilm := range fdb.Items {
			if oldFilm.Name == k {
				if oldFilm.Viewed > newItem.Lenght {
					newItem.Viewed = newItem.Lenght
					break
				}
				oldFilm.Viewed = newItem.Viewed
				break
			}
		}
		newItems = append(newItems, newItem)
	}
	fdb.Items = newItems
	fdb.UpdateTime()
	return nil
}
