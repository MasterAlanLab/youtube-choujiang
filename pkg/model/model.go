package model

type PrizeInput struct {
	Name         string `json:"name"`
	Image        string `json:"image"`
	Summary      string `json:"summary"`
	Description  string `json:"description"`
	ValueLabel   string `json:"valueLabel"`
	Kind         string `json:"kind"`
	Instructions string `json:"instructions"`
	Expiry       int64  `json:"expiry"`
	Content      string `json:"content"`
	Enabled      bool   `json:"enabled"`
}
type Prize struct {
	PrizeInput
	ID         string `json:"id"`
	HasContent bool   `json:"hasContent"`
}
type AwardInput struct {
	PrizeID  string `json:"prizeId,omitempty"`
	Name     string `json:"name"`
	Quantity int64  `json:"quantity"`
}
type Award struct {
	AwardInput
	PrizeName   string `json:"prizeName"`
	Image       string `json:"image"`
	Summary     string `json:"summary"`
	Description string `json:"description"`
	ValueLabel  string `json:"valueLabel"`
}
type Rules struct {
	Replies          bool     `json:"replies"`
	ExcludeOwner     bool     `json:"excludeOwner"`
	ExcludedChannels []string `json:"excludedChannels"`
	Keyword          string   `json:"keyword"`
	Multiple         bool     `json:"multiple"`
	History          bool     `json:"history"`
	HistoryEvent     string   `json:"historyEvent"`
	HistoryFrom      int64    `json:"historyFrom"`
	HistoryTo        int64    `json:"historyTo"`
}
type EventInput struct {
	Slug        string       `json:"slug"`
	Title       string       `json:"title"`
	Organizer   string       `json:"organizer"`
	Cover       string       `json:"cover"`
	Summary     string       `json:"summary"`
	Description string       `json:"description"`
	Rules       string       `json:"rules"`
	Video       string       `json:"video"`
	Zone        string       `json:"zone"`
	Start       int64        `json:"start"`
	End         int64        `json:"end"`
	DrawAt      int64        `json:"drawAt"`
	ClaimBy     int64        `json:"claimBy"`
	Visible     bool         `json:"visible"`
	Config      Rules        `json:"config"`
	Awards      []AwardInput `json:"awards"`
}
type Event struct {
	ID          string         `json:"id,omitempty"`
	Slug        string         `json:"slug"`
	Title       string         `json:"title"`
	Organizer   string         `json:"organizer"`
	Cover       string         `json:"cover"`
	Summary     string         `json:"summary"`
	Description string         `json:"description"`
	Rules       string         `json:"rules"`
	Video       string         `json:"video"`
	VideoTitle  string         `json:"videoTitle"`
	VideoImage  string         `json:"videoImage"`
	Zone        string         `json:"zone"`
	Start       int64          `json:"start"`
	End         int64          `json:"end"`
	DrawAt      int64          `json:"drawAt"`
	ClaimBy     int64          `json:"claimBy"`
	Status      string         `json:"status"`
	Awards      []Award        `json:"awards"`
	Slots       int64          `json:"slots"`
	Now         int64          `json:"now"`
	Winners     []PublicWinner `json:"winners,omitempty"`
}
type AdminEvent struct {
	Event
	Visible   bool   `json:"visible"`
	Config    Rules  `json:"config"`
	SyncState string `json:"syncState"`
	SyncError string `json:"syncError"`
	SyncAt    int64  `json:"syncAt"`
	SyncCount int64  `json:"syncCount"`
	Eligible  int64  `json:"eligible"`
	Digest    string `json:"digest,omitempty"`
}
type PublicWinner struct {
	Name               string `json:"name"`
	Award              string `json:"award"`
	Prize              string `json:"prize"`
	DrawnAt            int64  `json:"drawnAt"`
	Status             string `json:"status"`
	Comment            string `json:"comment"`
	CommentPublishedAt int64  `json:"commentPublishedAt"`
}
type Win struct {
	PublicWinner
	ID         string `json:"id"`
	EventID    string `json:"eventId,omitempty"`
	Slug       string `json:"slug"`
	Event      string `json:"event"`
	Kind       string `json:"kind"`
	Image      string `json:"image"`
	Zone       string `json:"zone"`
	ClaimBy    int64  `json:"claimBy"`
	ClaimedAt  int64  `json:"claimedAt"`
	CommentURL string `json:"commentUrl,omitempty"`
	NotifiedAt int64  `json:"notifiedAt,omitempty"`
}
type Content struct {
	Kind         string `json:"kind"`
	Value        string `json:"value,omitempty"`
	Instructions string `json:"instructions"`
	Expiry       int64  `json:"expiry"`
}
type InventoryItem struct {
	ID          string `json:"id"`
	PrizeID     string `json:"prizeId"`
	Fingerprint string `json:"fingerprint"`
	Expiry      int64  `json:"expiry"`
	Status      string `json:"status"`
}
type Comment struct {
	ID          string `json:"id"`
	Author      string `json:"author"`
	Body        string `json:"body"`
	PublishedAt int64  `json:"publishedAt"`
	Exclusion   string `json:"exclusion"`
}
type Audit struct {
	Actor   string `json:"actor"`
	Action  string `json:"action"`
	Subject string `json:"subject"`
	At      int64  `json:"at"`
}
