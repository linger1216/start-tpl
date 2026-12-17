package v1

// GlobalEyeNode 是通道树节点。
type GlobalEyeNode struct {
	Id       string           `json:"id"`
	ParentId *string          `json:"parentId"`
	Name     string           `json:"name"`
	Sort     int              `json:"sort"`
	Kind     string           `json:"kind"`
	Online   *bool            `json:"online"`
	Raw      map[string]any   `json:"raw"`
	Depth    int              `json:"depth"`
	Children []*GlobalEyeNode `json:"children"`
}

// GlobalEyeAccount 是全球眼平台账户(只暴露用户名,不返回密码)。
type GlobalEyeAccount struct {
	Username string `json:"username"`
}

// GlobalEyeStream 是通道播放地址。
type GlobalEyeStream struct {
	URL           string  `json:"url"`
	HTTPPlayerURL *string `json:"httpPlayerUrl"`
}
