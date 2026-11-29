package model

type ProductFilter struct {
	Page      int
    PerPage   int
    Search    string
    SortBy    string
    SortOrder string
    IsActive  *bool
}

