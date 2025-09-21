package constants

import "time"

// Cache keys
const (
	// Book cache keys
	BookKey          = "book:%d"
	BooksPageKey     = "books:page:%d:size:%d"
	BooksByAuthorKey = "books:author:%d:page:%d:size:%d"
	BookSearchKey    = "books:search:%s:page:%d:size:%d"
	
	// Author cache keys
	AuthorKey     = "author:%d"
	AuthorsPageKey = "authors:page:%d:size:%d"
	
	// User cache keys
	UserKey      = "user:%d"
	UsersPageKey = "users:page:%d:size:%d"
	UserByEmailKey    = "user:email:%s"
	UserByUsernameKey = "user:username:%s"
	
	// Authentication cache keys
	TokenBlacklistKey = "token:blacklist:%s"
	ResetTokenKey     = "reset:token:%s"
	
	// Search cache keys  
	SearchResultsKey = "search:%s:type:%s:page:%d:size:%d"
)

// Cache durations
const (
	ShortDuration  = 5 * time.Minute   // For frequently changing data
	MediumDuration = 15 * time.Minute  // Default duration
	LongDuration   = 1 * time.Hour     // For relatively stable data
	VeryLongDuration = 24 * time.Hour  // For very stable data
)