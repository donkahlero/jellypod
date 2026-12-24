package main

import (
	"fmt"

	"github.com/donkahlero/jellypod/jellyfin"
	"github.com/spf13/viper"
)

const (
	configPath = "$HOME/.jellypod"
)

func main() {
	viper.AddConfigPath(configPath)
	viper.SetConfigName("config")
	// The config file has no extension, so viper can't infer the format.
	viper.SetConfigType("yaml")

	if err := viper.ReadInConfig(); err != nil {
		panic(err)
	}

	jf := jellyfin.New()

	if err := jf.Login(); err != nil {
		panic(err)
	}

	artists, err := jf.AlbumArtists()
	if err != nil {
		panic(err)
	}

	for _, artist := range artists {
		if _, err := jf.Albums(artist); err != nil {
			panic(err)
		}

		for _, album := range artist.Albums {
			if _, err := jf.Tracks(album); err != nil {
				panic(err)
			}
		}
	}

	for _, artist := range artists {
		fmt.Println(artist)

		for _, album := range artist.Albums {
			fmt.Println("  ", album)

			for _, track := range album.Tracks {
				fmt.Println("     ", track)
			}
		}
	}
}
