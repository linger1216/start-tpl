package v1

// DataBureauResource 是数据局视频点位。
type DataBureauResource struct {
	Id   string `json:"id"`
	Name string `json:"name"`
}

// DataBureauStream 是数据局视频播放地址。
type DataBureauStream struct {
	URL string `json:"url"`
}
