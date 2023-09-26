package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
)

func main() {
	var debug bool
	flag.BoolVar(&debug, "debug", false, "enable debugging")

	var datafile string
	flag.StringVar(&datafile, "file", "tar.json", "the data file to use")

	flag.Parse()

	command := flag.Arg(0)
	subcommand := flag.Arg(1)

	data, err := ReadDataFromFile(datafile)
	if err != nil {
		data = NewData()
	}
	defer func() {
		if err := WriteDataToFile(datafile, data); err != nil {
			panic(err)
		}
	}()

	switch command {
	case "players":
		switch subcommand {
		case "add":
			name := flag.Arg(2)

			if _, ok := data.Players[name]; ok {
				panic("player already exists")
			}

			data.Players[name] = Player{}
		case "remove":
			name := flag.Arg(2)

			if _, ok := data.Players[name]; !ok {
				panic("player doesn't exist")
			}

			delete(data.Players, name)
		case "list":
			for name, player := range data.Players {
				fmt.Printf("%s) %v\n", name, player)
			}
		}
	case "seasons":
		switch subcommand {
		case "add":
			seasonNumber, err := strconv.ParseInt(flag.Arg(2), 10, 8)
			if err != nil {
				panic(err)
			}

			if _, ok := data.Seasons[int(seasonNumber)]; ok {
				panic("season already exists")
			}

			data.Seasons[int(seasonNumber)] = Season{}
		case "remove":
			seasonNumber, err := strconv.ParseInt(flag.Arg(2), 10, 8)
			if err != nil {
				panic(err)
			}

			if _, ok := data.Seasons[int(seasonNumber)]; !ok {
				panic("season doesn't exist")
			}

			delete(data.Seasons, int(seasonNumber))
		case "list":
			for i, season := range data.Seasons {
				fmt.Printf("%d) %v\n", i, season)
			}
		}
	case "teams":
		switch subcommand {
		case "add":
			seasonNumber, err := strconv.ParseInt(flag.Arg(2), 10, 8)
			if err != nil {
				panic(err)
			}

			season, ok := data.Seasons[int(seasonNumber)]
			if !ok {
				panic("season doesn't exists")
			}

			season.Teams = append(data.Seasons[int(seasonNumber)].Teams, Team{
				PartnerA: flag.Arg(3),
				PartnerB: flag.Arg(4),
			})

			data.Seasons[int(seasonNumber)] = season
		case "remove":
			seasonNumber, err := strconv.ParseInt(flag.Arg(2), 10, 8)
			if err != nil {
				panic(err)
			}

			season, ok := data.Seasons[int(seasonNumber)]
			if !ok {
				panic("season doesn't exists")
			}

			team, err := strconv.ParseInt(flag.Arg(3), 10, 8)
			if err != nil {
				panic(err)
			}
			if int(team) > len(season.Teams) {
				panic("team doesn't exist")
			}

			season.Teams = append(season.Teams[:team-1], season.Teams[team:]...)

			data.Seasons[int(seasonNumber)] = season
		case "list":
			seasonNumber, err := strconv.ParseInt(flag.Arg(2), 10, 8)
			if err != nil {
				panic(err)
			}

			season, ok := data.Seasons[int(seasonNumber)]
			if !ok {
				panic("season doesn't exists")
			}

			for i, team := range season.Teams {
				fmt.Printf("%d)\t%v\n", i+1, team)
			}
		default:
			panic(fmt.Sprintf("unknown command: %s", subcommand))
		}
	case "legs":
		switch subcommand {
		case "add":
			seasonNumber, err := strconv.ParseInt(flag.Arg(2), 10, 8)
			if err != nil {
				panic(err)
			}

			season, ok := data.Seasons[int(seasonNumber)]
			if !ok {
				panic("season doesn't exists")
			}

			season.Legs = append(data.Seasons[int(seasonNumber)].Legs, Leg{
				Locale: flag.Arg(3),
			})

			data.Seasons[int(seasonNumber)] = season
		case "remove":
			seasonNumber, err := strconv.ParseInt(flag.Arg(2), 10, 8)
			if err != nil {
				panic(err)
			}

			season, ok := data.Seasons[int(seasonNumber)]
			if !ok {
				panic("season doesn't exists")
			}

			leg, err := strconv.ParseInt(flag.Arg(3), 10, 8)
			if err != nil {
				panic(err)
			}
			if int(leg) > len(season.Legs) {
				panic("leg doesn't exist")
			}

			season.Legs = append(season.Legs[:leg-1], season.Legs[leg:]...)

			data.Seasons[int(seasonNumber)] = season
		case "list":
			seasonNumber, err := strconv.ParseInt(flag.Arg(2), 10, 8)
			if err != nil {
				panic(err)
			}

			season, ok := data.Seasons[int(seasonNumber)]
			if !ok {
				panic("season doesn't exists")
			}

			for i, leg := range season.Legs {
				fmt.Printf("%d)\t%v\n", i+1, leg)
			}
		default:
			panic(fmt.Sprintf("unknown command: %s", subcommand))
		}
	case "places":
		HandlePlacesSubcommands(data, subcommand, flag.Args()[2:])
	default:
		panic(fmt.Sprintf("unknown command: %s", command))
	}
}

func ReadDataFromFile(filename string) (*Data, error) {
	var data Data
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to open data file: %s", err)
	}
	defer file.Close()

	fileContents, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("failed to read data file: %s", err)
	}

	if err := json.Unmarshal(fileContents, &data); err != nil {
		return nil, fmt.Errorf("failed to parse data file: %s", err)
	}

	return &data, nil
}

func WriteDataToFile(filename string, data *Data) error {
	file, err := os.OpenFile(filename, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0744)
	if err != nil {
		return fmt.Errorf("failed to open data file: %s", err)
	}
	defer file.Close()

	out, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal data: %s", err)
	}

	if _, err := file.Write(out); err != nil {
		return fmt.Errorf("failed to write to the data file: %s", err)
	}

	return nil
}

type Data struct {
	Players map[string]Player
	Seasons map[int]Season
}

func NewData() *Data {
	return &Data{
		Players: make(map[string]Player),
		Seasons: make(map[int]Season),
	}
}

type Season struct {
	Teams []Team
	Legs  []Leg
}

type Player struct {
	Name string
}

type PlayerRankings struct {
	Player   Player
	Rankings []Ranking
}

type Team struct {
	PartnerA, PartnerB string
}

type Ranking struct {
	Ranking int
	Team    Team
}

type Place struct {
	Place      int
	Eliminated bool
	Team       Team
}

type Leg struct {
	Locale         string
	PlayerRankings []PlayerRankings
	Places         []Place
}
