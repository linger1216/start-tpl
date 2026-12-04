package v1

// DemoGridItem 是网格履职的一行。
type DemoGridItem struct {
	Id        string `json:"id"`
	Name      string `json:"name"`
	TownName  string `json:"townName"`
	TownId    string `json:"townId"`
	OwnerName string `json:"ownerName"`
	OwnerId   string `json:"ownerId"`
	Duty      string `json:"duty"`
	Remark    string `json:"remark"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}
