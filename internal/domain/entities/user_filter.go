package entities

// UserFilter represents filtering options for user queries
type UserFilter struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Rank     string `json:"rank"`
	IsActive *bool  `json:"is_active"`
	Page     int    `json:"page"`
	Limit    int    `json:"limit"`
	Sort     string `json:"sort"`
	Order    string `json:"order"`
}

// SetDefaults sets default values for the filter
func (f *UserFilter) SetDefaults() {
	if f.Page <= 0 {
		f.Page = 1
	}
	if f.Limit <= 0 {
		f.Limit = 10
	}
	if f.Limit > 100 {
		f.Limit = 100
	}
	if f.Sort == "" {
		f.Sort = "name"
	}
	if f.Order == "" {
		f.Order = "asc"
	}
}

// GetOffset calculates the offset for pagination
func (f *UserFilter) GetOffset() int {
	return (f.Page - 1) * f.Limit
}
