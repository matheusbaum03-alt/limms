package dbtypes

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	videohandler "limms/videoHandler"
)

type Meta struct {
	Name       string `json:"name"`
	LastUpdate string `json:"lastUpdate"`
}

func (m *Meta) UpdateTime() {
	m.LastUpdate = time.Now().Format(time.RFC3339)
}

type VideoItem struct {
	Name   string `json:"name"`
	Length int64  `json:"length"`
	Viewed int64  `json:"viewed"`
	File   string `json:"file"`
}
type FilmDB struct {
	Meta
	Root  string      `json:"root"`
	Items []VideoItem `json:"items"`
}
type SerieVideoItem struct {
	VideoItem
	Number int `json:"number"`
}
type Season struct {
	Number   int              `json:"number"`
	Episodes []SerieVideoItem `json:"episodes"`
}
type Serie struct {
	Meta
	Seasons []Season `json:"seasons"`
}

type SeriesDB struct {
	Meta
	Root  string  `json:"root"`
	Items []Serie `json:"items"`
}

type AudioItem struct {
	Name   string `json:"name"`
	File   string `json:"file"`
	Length int64  `json:"length"`
}

type Album struct {
	Name  string      `json:"name"`
	Root  string      `json:"root"`
	Items []AudioItem `json:"items"`
}

type MusicDB struct {
	Meta
	Root  string  `json:"root"`
	Items []Album `json:"items"`
}

type FullDB struct {
	Meta
	Root string   `json:"root"`
	MDB  MusicDB  `json:"mdb"`
	SBD  SeriesDB `json:"sdb"`
	FBD  FilmDB   `json:"fdb"`
}

func ReadExistingDB(root string) (FullDB, error) {
	input, err := os.Open(filepath.Join(root, ".limms", "db.json"))
	if err != nil {
		return FullDB{}, err
	}
	defer func() {
		err = input.Close()
		if err != nil {
			fmt.Printf("Warning: %s\n", err.Error())
		}
	}()
	dec := json.NewDecoder(input)
	var out FullDB
	err = dec.Decode(&out)
	if err != nil {
		return FullDB{}, err
	}
	return out, nil
}

func InitDB(name, root string) (FullDB, error) {
	err := os.Mkdir(".limms", 0o755)
	if err != nil {
		return FullDB{}, err
	}
	db := FullDB{
		Name: name,
		Root: root,
		MDB:  MusicDB{},
		SBD:  SeriesDB{},
		FBD:  FilmDB{},
	}
	db.UpdateTime()
	return db, nil
}

func (db FullDB) CommitChages() error {
	out, err := os.Create(filepath.Join(".limms", "db.json"))
	if err != nil {
		return err
	}
	defer func() {
		err := out.Close()
		if err != nil {
			fmt.Printf("Warning: %s\n", err.Error())
		}
	}()
	enc := json.NewEncoder(out)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	err = enc.Encode(db)
	if err != nil {
		return err
	}
	return nil
}

func (db *FullDB) ReloadDB() error {
	var wg sync.WaitGroup
	defer db.UpdateTime()
	errch := make(chan error, 3)
	wg.Go(func() {
		errch <- db.MDB.ReloadDB()
	})
	wg.Go(func() {
		errch <- db.FBD.ReloadDB()
	})
	wg.Go(func() {
		errch <- db.SBD.ReloadDB()
	})
	wg.Wait()
	close(errch)
	for err := range errch {
		if err != nil {
			return err
		}
	}
	return nil
}

func (mdb *MusicDB) ReloadDB() error {
	albumCandidates := make(map[string]struct{})
	root, err := os.ReadDir(mdb.Root)
	if err != nil {
		return err
	}
	for _, entrie := range root {
		if !entrie.IsDir() {
			fmt.Printf("Warning file at music db root: %s\n", filepath.Join(mdb.Root, entrie.Name()))
			continue
		}
		firstLayerCandidates, err := os.ReadDir(filepath.Join(mdb.Root, entrie.Name()))
		if err != nil {
			return err
		}
		for _, flc := range firstLayerCandidates {
			if flc.IsDir() {
				albumCandidates[filepath.Join(entrie.Name(), flc.Name())] = struct{}{}
			} else {
				albumCandidates[filepath.Join(entrie.Name())] = struct{}{}
			}
		}
	}
	var rebuild []Album
	for path := range albumCandidates {
		var newItems []AudioItem
		e, err := os.ReadDir(filepath.Join(mdb.Root, path))
		if err != nil {
			return err
		}
		for _, music := range e {
			if music.IsDir() {
				fmt.Printf("Warning no directories inside albums tought root/grand folder/album is ok! happpened in %s\n", filepath.Join(mdb.Root, path, music.Name()))
				continue
			}
			if filepath.Ext(music.Name()) != ".wav" && filepath.Ext(music.Name()) != ".mp3" && filepath.Ext(music.Name()) != ".flac" {
				fmt.Printf("Warning weird file %s should only be audio file\n", filepath.Join(mdb.Root, path, music.Name()))
				continue
			}
			fmt.Printf("Indexing: %s\n", filepath.Join(mdb.Root, path, music.Name()))

			name, length, err := videohandler.ParseMusic(filepath.Join(mdb.Root, path, music.Name()))
			if err != nil {
				return err
			}
			newItems = append(newItems, AudioItem{
				Name:   name,
				Length: length,
				File:   filepath.Join(mdb.Root, path, music.Name()),
			})
		}
		newAlbum := Album{
			Name:  filepath.Base(path),
			Root:  path,
			Items: newItems,
		}
		rebuild = append(rebuild, newAlbum)
	}
	mdb.UpdateTime()
	mdb.Items = rebuild
	return nil
}

func (fdb *FilmDB) ReloadDB() error {
	films, err := os.ReadDir(fdb.Root)
	if err != nil {
		return err
	}
	has := make(map[string]string)
	for _, filmDir := range films {
		if !filmDir.IsDir() {
			continue
		}
		sub, err := os.ReadDir(filepath.Join(fdb.Root, filmDir.Name()))
		if err != nil {
			return err
		}
		found := false
		for _, film := range sub {
			switch strings.ToLower(filepath.Ext(filepath.Join(fdb.Root, filmDir.Name(), film.Name()))) {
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
		file := filepath.Join(fdb.Root, k, v)
		lenght, err := videohandler.VideoDuration(file)
		if err != nil {
			return err
		}
		newItem := VideoItem{
			Name:   k,
			File:   file,
			Length: lenght,
			Viewed: 0,
		}
		for _, oldFilm := range fdb.Items {
			if oldFilm.Name == k {
				if oldFilm.Viewed > newItem.Length {
					newItem.Viewed = newItem.Length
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

func NewFilmDBFilled(name string, dir string) (FilmDB, error) {
	db := FilmDB{
		Name:  name,
		Root:  dir,
		Items: nil,
	}
	err := db.ReloadDB()
	if err != nil {
		return FilmDB{}, err
	}
	return db, nil
}

func NewMusicDBFilled(name, dir string) (MusicDB, error) {
	db := MusicDB{
		Name:  name,
		Root:  dir,
		Items: nil,
	}
	err := db.ReloadDB()
	if err != nil {
		return MusicDB{}, err
	}
	return db, nil
}

func parseEpName(name string) (string, int, error) {
	p := regexp.MustCompile(`^(?i)(.+?)\s+ep(\d+)\.(mp4|mkv)$`)
	matches := p.FindStringSubmatch(name)
	if matches == nil {
		return "", 0, fmt.Errorf("invalid name should be <ep name> ep<num of ep>.<mp4|mkv>, bad name was %s", name)
	}
	epNum, err := strconv.Atoi(matches[2])
	if err != nil {
		return "", 0, err
	}
	return strings.TrimSpace(matches[1]), epNum, nil
}

func (sdb *SeriesDB) ReloadDB() error {
	series, err := os.ReadDir(sdb.Root)
	if err != nil {
		return err
	}
	var rebuild []Serie
	for _, serie := range series {
		if !serie.IsDir() {
			fmt.Printf("Warning: found weird file at %s please remove it should only be directories\n", filepath.Join(sdb.Root, serie.Name()))
			continue
		}
		seasons, err := os.ReadDir(filepath.Join(sdb.Root, serie.Name()))
		if err != nil {
			return err
		}
		var newSeasons []Season
		for _, season := range seasons {
			if !season.IsDir() {
				fmt.Printf("Warning: found weird file at %s please remove it should only be directories\n", filepath.Join(sdb.Root, serie.Name(), season.Name()))
				continue
			}
			sep := strings.Split(season.Name(), " ")
			num, err := strconv.Atoi(sep[1])
			if err != nil {
				return err
			}
			eps, err := os.ReadDir(filepath.Join(sdb.Root, serie.Name(), season.Name()))
			if err != nil {
				return err
			}
			var newEps []SerieVideoItem
			for _, episode := range eps {
				if strings.ToLower(filepath.Ext(episode.Name())) != ".mp4" && strings.ToLower(filepath.Ext(episode.Name())) != ".mkv" {
					fmt.Printf("Warning unknown file: %s maybe not supported? Sidecar files are still to be implemented\n", filepath.Join(sdb.Root, serie.Name(), season.Name(), episode.Name()))
					continue
				}
				pathToFile := filepath.Join(sdb.Root, serie.Name(), season.Name(), episode.Name())
				epName, epNumm, err := parseEpName(episode.Name())
				if err != nil {
					fmt.Printf("Warning error adding episode %s\n", err.Error())
					continue
				}
				fmt.Printf("Indexing: %s\n", pathToFile)
				duration, err := videohandler.VideoDuration(pathToFile)
				if err != nil {
					return err
				}
				oldWatch := int64(0)
				for _, sr := range sdb.Items {
					if sr.Name != serie.Name() {
						continue
					}
					for _, se := range sr.Seasons {
						if se.Number != num {
							continue
						}
						for _, e := range se.Episodes {
							if pathToFile != e.File {
								continue
							}
							e.Viewed = oldWatch
						}
					}
				}
				if oldWatch > duration {
					oldWatch = duration
				}
				newEps = append(newEps, SerieVideoItem{
					Name:   epName,
					Number: epNumm,
					File:   pathToFile,
					Length: duration,
					Viewed: oldWatch,
				})
			}
			newSeasons = append(newSeasons, Season{
				Number:   num,
				Episodes: newEps,
			})
		}
		newSerie := Serie{
			Name:    serie.Name(),
			Seasons: newSeasons,
		}
		newSerie.UpdateTime()
		rebuild = append(rebuild, newSerie)
	}
	sdb.UpdateTime()
	sdb.Items = rebuild
	return nil
}

func NewSeriesDBFilled(name, dir string) (SeriesDB, error) {
	db := SeriesDB{
		Name:  name,
		Root:  dir,
		Items: nil,
	}
	err := db.ReloadDB()
	if err != nil {
		return SeriesDB{}, err
	}
	return db, nil
}
