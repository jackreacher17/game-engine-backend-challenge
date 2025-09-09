package models

// Submission represents a user answer submission sent to the API.
type Submission struct {
    UserID  int64 `json:"user_id" binding:"required"`
    Correct bool  `json:"correct"`
}
