package anilist

// MediaTitle holds localized titles from AniList.
type MediaTitle struct {
	Romaji  string `json:"romaji"`
	English string `json:"english"`
	Native  string `json:"native"`
}

// DisplayTitle returns the preferred readable title.
func (t MediaTitle) DisplayTitle() string {
	if t.English != "" {
		return t.English
	}
	if t.Romaji != "" {
		return t.Romaji
	}
	return t.Native
}

// CoverImage holds cover URLs and accent color.
type CoverImage struct {
	Large string `json:"large"`
	Color string `json:"color"`
}

// StudioNode represents an animation studio.
type StudioNode struct {
	ID                int    `json:"id"`
	Name              string `json:"name"`
	IsAnimationStudio bool   `json:"isAnimationStudio"`
}

// Media represents an Anime or Manga entry on AniList.
type Media struct {
	ID           int        `json:"id"`
	Title        MediaTitle `json:"title"`
	Type         string     `json:"type"`
	Format       string     `json:"format"`
	Status       string     `json:"status"`
	Description  string     `json:"description"`
	Episodes     int        `json:"episodes"`
	Chapters     int        `json:"chapters"`
	Volumes      int        `json:"volumes"`
	AverageScore int        `json:"averageScore"`
	Popularity   int        `json:"popularity"`
	Season       string     `json:"season"`
	SeasonYear   int        `json:"seasonYear"`
	Genres       []string   `json:"genres"`
	SiteURL      string     `json:"siteUrl"`
	CoverImage   CoverImage `json:"coverImage"`
	Studios      struct {
		Nodes []StudioNode `json:"nodes"`
	} `json:"studios"`
}

// Character represents a character entry on AniList.
type Character struct {
	ID   int `json:"id"`
	Name struct {
		Full   string `json:"full"`
		Native string `json:"native"`
	} `json:"name"`
	Description string `json:"description"`
	Favourites  int    `json:"favourites"`
	SiteURL     string `json:"siteUrl"`
	Image       struct {
		Large string `json:"large"`
	} `json:"image"`
	Media struct {
		Nodes []struct {
			Title MediaTitle `json:"title"`
			Type  string     `json:"type"`
		} `json:"nodes"`
	} `json:"media"`
}

// AiringSchedule represents an upcoming episode broadcast on AniList.
type AiringSchedule struct {
	ID       int   `json:"id"`
	AiringAt int64 `json:"airingAt"`
	Episode  int   `json:"episode"`
	Media    struct {
		Title   MediaTitle `json:"title"`
		SiteURL string     `json:"siteUrl"`
		Format  string     `json:"format"`
	} `json:"media"`
}

// StudioDetail represents a studio and its notable media.
type StudioDetail struct {
	ID                int    `json:"id"`
	Name              string `json:"name"`
	IsAnimationStudio bool   `json:"isAnimationStudio"`
	Favourites        int    `json:"favourites"`
	SiteURL           string `json:"siteUrl"`
	Media             struct {
		Nodes []Media `json:"nodes"`
	} `json:"media"`
}
