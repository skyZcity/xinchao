package flashcard

import "time"

// Deck represents a group of flashcards (pre-built or user-created).
type Deck struct {
	ID          int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID      *int64    `gorm:"column:user_id" json:"user_id"`
	Title       string    `gorm:"size:200;not null" json:"title"`
	Language    string    `gorm:"size:2;not null" json:"language"`
	Description string    `gorm:"default:''" json:"description"`
	IsPrebuilt  bool      `gorm:"default:false" json:"is_prebuilt"`
	SortOrder   int       `gorm:"default:0" json:"sort_order"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`

	// populated via join when querying with user progress
	TotalCards  int `gorm:"-" json:"total_cards,omitempty"`
	LearnedCards int `gorm:"-" json:"learned_cards,omitempty"`
	DueCards    int `gorm:"-" json:"due_cards,omitempty"`
}

func (Deck) TableName() string {
	return "flashcard_decks"
}

// Card is a single flashcard entry in a deck.
type Card struct {
	ID              int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	DeckID          int64     `gorm:"not null;index" json:"deck_id"`
	FrontText        string    `gorm:"size:500;not null" json:"front_text"`
	BackText         string    `gorm:"size:500;not null" json:"back_text"`
	Pronunciation    string    `gorm:"size:300;default:''" json:"pronunciation"`
	IPA              string    `gorm:"size:300;default:''" json:"ipa"`              // IPA phonetic notation (vi/en)
	Furigana         string    `gorm:"size:500;default:''" json:"furigana"`         // Kana reading for Japanese kanji
	Pinyin           string    `gorm:"size:300;default:''" json:"pinyin"`           // Pinyin for Chinese text
	ExampleSentence  string    `gorm:"size:500;default:''" json:"example_sentence"`
	ExampleTranslation string `gorm:"size:500;default:''" json:"example_translation"`
	SortOrder       int       `gorm:"default:0" json:"sort_order"`
	CreatedAt       time.Time `gorm:"autoCreateTime" json:"created_at"`
}

func (Card) TableName() string {
	return "flashcard_cards"
}

// Review stores a user's SRS state for a specific card.
type Review struct {
	ID          int64      `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID      int64      `gorm:"not null;index" json:"user_id"`
	CardID      int64      `gorm:"not null" json:"card_id"`
	DeckID      int64      `gorm:"not null" json:"deck_id"`
	EaseFactor  float64    `gorm:"default:2.5" json:"ease_factor"`
	Interval    int        `gorm:"default:0" json:"interval"`
	Repetitions int        `gorm:"default:0" json:"repetitions"`
	NextReview  time.Time  `gorm:"type:date;not null" json:"next_review"`
	LastReview  *time.Time `gorm:"" json:"last_review"`
	CreatedAt   time.Time  `gorm:"autoCreateTime" json:"created_at"`
}

func (Review) TableName() string {
	return "flashcard_reviews"
}

// ReviewCard is a card joined with its review state for the review session UI.
type ReviewCard struct {
	Card
	EaseFactor  float64    `json:"ease_factor"`
	Interval    int        `json:"interval"`
	Repetitions int        `json:"repetitions"`
	NextReview  time.Time  `json:"next_review"`
	LastReview  *time.Time `json:"last_review"`
}

// DeckStats holds review statistics for a deck.
type DeckStats struct {
	DeckID       int64 `json:"deck_id"`
	TotalCards   int   `json:"total_cards"`
	LearnedCards int   `json:"learned_cards"` // cards with repetitions > 0
	DueCards     int   `json:"due_cards"`      // cards due for review today
	NewCards     int   `json:"new_cards"`      // cards never reviewed
}
