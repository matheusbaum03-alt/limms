package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	dbtypes "limms/dbTypes"
)

type tempDB struct {
	Name string           `json:"name"`
	Root string           `json:"root"`
	FDB  dbtypes.FilmDB   `json:"fdb"`
	SDB  dbtypes.SeriesDB `json:"sdb"`
	MDB  dbtypes.MusicDB  `json:"mdb"`
}

func main() {
	if len(os.Args) < 2 {
		log.Fatal("Must contain directory root")
	}
	out, err := os.Create("out.json")
	if err != nil {
		log.Fatal(err.Error())
	}
	defer func() {
		err := out.Close()
		if err != nil {
			fmt.Println("Warning: " + err.Error())
		}
	}()
	db := tempDB{
		Name: "test",
		Root: os.Args[1],
	}
	err = os.Chdir(os.Args[1])
	if err != nil {
		log.Fatal(err.Error())
	}
	wg := sync.WaitGroup{}
	wg.Go(func() {
		fdb, err := dbtypes.NewFilmDBFilled("Films", "filmes")
		if err != nil {
			log.Fatal(err.Error())
		}
		db.FDB = fdb
	})
	wg.Go(func() {
		mdb, err := dbtypes.NewMusicDBFilled("Musics", "music")
		if err != nil {
			log.Fatal(err.Error())
		}
		db.MDB = mdb
	})
	wg.Go(func() {
		sdb, err := dbtypes.NewSeriesDBFilled("Series", "series")
		if err != nil {
			log.Fatal(err.Error())
		}
		db.SDB = sdb
	})
	wg.Wait()
	fmt.Println("done")
	dec := json.NewEncoder(out)
	dec.SetEscapeHTML(false)
	dec.SetIndent("", "  ")
	if err := dec.Encode(db); err != nil {
		log.Fatal(err.Error())
	}
	for {
		time.Sleep(1 * time.Second)
	}
}
