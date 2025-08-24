package q5pg_construct_a_sca

import (
	"time"
)

type Tracker struct {
	ID        string    `bson:"_id" json:"id"`
	UserID    string    `bson:"user_id" json:"user_id"`
	AppID     string    `bson:"app_id" json:"app_id"`
	EventName string    `bson:"event_name" json:"event_name"`
	EventData string    `bson:"event_data" json:"event_data"`
	CreatedAt time.Time `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time `bson:"updated_at" json:"updated_at"`
}

type TrackerFilter struct {
	UserID    string `json:"user_id"`
	AppID     string `json:"app_id"`
	EventName string `json:"event_name"`
	FromDate  string `json:"from_date"`
	ToDate    string `json:"to_date"`
	Limit     int    `json:"limit"`
	Offset    int    `json:"offset"`
}

type TrackerService interface {
	CreateTracker(Tracker) error
	GetTrackers(TrackerFilter) ([]Tracker, error)
	UpdateTracker(Tracker) error
	DeleteTracker(string) error
}

type TrackerRepository interface {
	Create(Tracker) error
	Read(TrackerFilter) ([]Tracker, error)
	Update(Tracker) error
	Delete(string) error
}