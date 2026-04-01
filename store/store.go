package store

type Feed struct {
	URL string
}

type Article struct {
	Title       string
	FeedURL     string
	Description string
	URL         string
}

type Store struct {
	feeds    []Feed
	articles []Article
}

func New() *Store {
	return &Store{
		feeds:    []Feed{},
		articles: []Article{},
	}
}

func (s *Store) AddFeed(URL string) {
	var feed Feed = Feed{URL: URL}

	s.feeds = append(s.feeds, feed)
}

func (s *Store) GetFeeds() []Feed {
	return s.feeds
}

func (s *Store) AddArticle(title string, feedURL string, description string, URL string) {
	var article Article = Article{Title: title, FeedURL: feedURL, Description: description, URL: URL}

	s.articles = append(s.articles, article)
}

func (s *Store) GetArticles() []Article {
	return s.articles
}
