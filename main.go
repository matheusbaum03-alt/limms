package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	dbtypes "limms/dbTypes"
)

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
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	db := dbtypes.FilmDB{
		Name:       "Films",
		LastUpdate: time.Now().String(),
		Dir:        os.Args[1],
		Items:      nil,
	}
	err = db.ReloadDB()
	if err != nil {
		log.Fatal(err.Error())
	}
	enc.Encode(db)
}
