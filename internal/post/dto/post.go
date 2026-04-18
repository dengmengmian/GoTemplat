package dto

// 本文件定义帖子模块的查询参数和响应结构。

// TagResponse 表示文章接口返回的标签信息。
type TagResponse struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
	Slug  string `json:"slug"`
	Color string `json:"color"`
}

// PostResponse 表示文章列表或详情接口的响应数据。
type PostResponse struct {
	ID           int64         `json:"id"`
	PostID       string        `json:"post_id"`
	CategoryID   int64         `json:"category_id"`
	ProjectID    string        `json:"project_id"`
	UserID       int64         `json:"user_id"`
	Author       string        `json:"author"`
	Title        string        `json:"title"`
	Content      string        `json:"content"`
	HTMLContent  string        `json:"html_content"`
	Description  string        `json:"description"`
	Icon         string        `json:"icon"`
	View         int64         `json:"view"`
	Type         int16         `json:"type"`
	Status       int16         `json:"status"`
	UnitPrice    int           `json:"unit_price"`
	Location     string        `json:"location"`
	People       string        `json:"people"`
	Time         string        `json:"time"`
	ShowTime     string        `json:"show_time"`
	DynamicType  string        `json:"dynamic_type"`
	Sort         int64         `json:"sort"`
	EventStartAt string        `json:"event_start_at"`
	EventEndAt   string        `json:"event_end_at"`
	RegisterURL  string        `json:"register_url"`
	Tags         []TagResponse `json:"tags"`
	CreatedAt    string        `json:"created_at"`
	UpdatedAt    string        `json:"updated_at"`
}

// ListQuery 表示文章列表接口支持的查询条件。
type ListQuery struct {
	Page        int    `form:"page" binding:"omitempty,min=1"`
	PerPage     int    `form:"per_page" binding:"omitempty,min=1,max=100"`
	Keyword     string `form:"keyword" binding:"omitempty,max=100"`
	Tag         string `form:"tag" binding:"omitempty,max=50"`
	Status      *int16 `form:"status" binding:"omitempty,oneof=0 1 2"`
	Type        *int16 `form:"type" binding:"omitempty"`
	DynamicType string `form:"dynamic_type" binding:"omitempty,max=50"`
}

// DetailQuery 表示文章详情接口支持的查询条件。
type DetailQuery struct {
	Password string `form:"password" binding:"omitempty,max=128"`
}
