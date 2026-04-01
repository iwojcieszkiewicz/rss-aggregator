package fetcher

import (
	"encoding/xml"
	"errors"
	"fmt"
	"net/http"
)

type RSSFeed struct {
	Channel Channel `xml:"channel"`
}

type Channel struct {
	Items []Item `xml:"item"`
}

type Item struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
}

func Fetch(url string) (RSSFeed, error) {
	response, err := http.Get(url)
	if err != nil {
		fmt.Println("Błąd w pobieraniu danych")
		return RSSFeed{}, errors.New("Błąd w pobieraniu danych")
	}
	defer response.Body.Close()
	var feed RSSFeed
	if err := xml.NewDecoder(response.Body).Decode(&feed); err != nil {
		return RSSFeed{}, err
	}

	return feed, nil
}
