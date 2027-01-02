package main

import (
	"fmt"
	"log"
	"os"

	dbtypes "limms/dbTypes"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("To short my man need root")
	}
	err := os.Chdir(os.Args[1])
	if err != nil {
		log.Fatal(err.Error())
	}

	db, err := dbtypes.InitDB("DB", os.Args[1])
	if err != nil {
		log.Fatal(err.Error())
	}
	db.MDB.Root = "music"
	db.MDB.Name = "Music"
	db.FBD.Name = "Films"
	db.FBD.Root = "filmes"
	db.SBD.Name = "Anime"
	db.SBD.Root = "series"
	err = db.ReloadDB()
	if err != nil {
		log.Fatal(err.Error())
	}
	err = db.CommitChages()
	if err != nil {
		log.Fatal(err.Error())
	}
	fmt.Println("Enter to close")
	fmt.Scanln()
}
