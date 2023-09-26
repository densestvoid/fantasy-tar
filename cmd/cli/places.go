package main

import (
	"flag"
	"fmt"
	"strconv"
)

func HandlePlacesSubcommands(data *Data, subcommand string, args []string) {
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

		leg, err := strconv.ParseInt(flag.Arg(3), 10, 8)
		if err != nil {
			panic(err)
		}
		if int(leg) > len(season.Legs) {
			panic("leg doesn't exist")
		}

		for i, leg := range season.Legs {
			fmt.Printf("%d:%s)\t%v\n", i+1, leg.Locale, leg.Places)
		}
	default:
		panic(fmt.Sprintf("unknown command: %s", subcommand))
	}
}
