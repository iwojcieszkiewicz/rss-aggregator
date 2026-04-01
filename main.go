package main

import (
	"fmt"
	"net/http"
	"rss-aggregator/fetcher"
	"rss-aggregator/handler"
	"rss-aggregator/store"
	"time"

	"github.com/gorilla/mux"
)

func main() {
	store := store.New()
	handler := handler.New(store)
	router := mux.NewRouter()

	router.HandleFunc("/feeds", handler.AddFeed).Methods("POST")
	router.HandleFunc("/feeds", handler.GetFeeds).Methods("GET")
	router.HandleFunc("/articles", handler.GetArticles).Methods("GET")

	go func() {
		for {
			feeds := store.GetFeeds()
			for _, feed := range feeds {
				RSSFeed, err := fetcher.Fetch(feed.URL)
				if err != nil {
					continue
				}
				for _, items := range RSSFeed.Channel.Items {
					store.AddArticle(items.Title, feed.URL, items.Description, items.Link)
				}
			}
			time.Sleep(5 * time.Second)
		}
	}()

	fmt.Println("Serwer działa")
	http.ListenAndServe(":8080", router)
}
