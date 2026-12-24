package v1

import "github.com/gogf/gf/v2/frame/g"

type GisSummary struct {
	Grids       int `json:"grids"`
	AreaGrids   int `json:"areaGrids"`
	FireGrids   int `json:"fireGrids"`
	DutyGrids   int `json:"dutyGrids"`
	Communities int `json:"communities"`
	Buildings   int `json:"buildings"`
	Pois        int `json:"pois"`
	Villages    int `json:"villages"`
}

type GisSummaryReq struct {
	g.Meta `path:"/gis/summary" method:"get" tags:"GIS" summary:"GIS 基础数据总览"`
}
type GisSummaryRes = GisSummary

type GisGrid struct {
	Id          int      `json:"id"`
	Kind        string   `json:"kind"`
	Level       int      `json:"level"`
	Code        string   `json:"code"`
	Name        string   `json:"name"`
	ParentCode  *string  `json:"parentCode"`
	Jiedao      string   `json:"jiedao"`
	Ztype       *string  `json:"ztype"`
	AreaMeters  *float64 `json:"areaMeters"`
	CenterLng   *float64 `json:"centerLng"`
	CenterLat   *float64 `json:"centerLat"`
	Geometry    string   `json:"geometry,omitempty"`
	Attrs       *string  `json:"attrs,omitempty"`
	HasGeometry bool     `json:"hasGeometry"`
}

type GisCommunity struct {
	Id            int      `json:"id"`
	Name          string   `json:"name"`
	RegionXq      *string  `json:"regionXq"`
	Jiedao        *string  `json:"jiedao"`
	TypeName      string   `json:"typeName"`
	Source        *string  `json:"source"`
	Addresses     []string `json:"addresses"`
	CenterLng     *float64 `json:"centerLng"`
	CenterLat     *float64 `json:"centerLat"`
	Geometry      string   `json:"geometry,omitempty"`
	GridName      *string  `json:"gridName"`
	GridCode      *string  `json:"gridCode"`
	Alias         []string `json:"alias"`
	RegionJw      *string  `json:"regionJw"`
	UpdatedAt     string   `json:"updatedAt"`
	HasGeometry   bool     `json:"hasGeometry"`
	BuildingCount int      `json:"buildingCount"`
	PoiCount      int      `json:"poiCount"`
}

type GisBuilding struct {
	Id            int      `json:"id"`
	Uid           string   `json:"uid"`
	BuildingNo    *string  `json:"buildingNo"`
	TypeName      string   `json:"typeName"`
	CenterLng     *float64 `json:"centerLng"`
	CenterLat     *float64 `json:"centerLat"`
	Geometry      string   `json:"geometry,omitempty"`
	GridName      *string  `json:"gridName"`
	GridCode      *string  `json:"gridCode"`
	CommunityId   *int     `json:"communityId"`
	VillageId     *int     `json:"villageId"`
	VillageName   *string  `json:"villageName"`
	CommunityName *string  `json:"communityName"`
	UpdatedAt     string   `json:"updatedAt"`
	HasGeometry   bool     `json:"hasGeometry"`
}

type GisPoi struct {
	Id            int      `json:"id"`
	Uid           string   `json:"uid"`
	Name          *string  `json:"name"`
	TypeName      *string  `json:"typeName"`
	Exttype       *string  `json:"exttype"`
	Addresses     []string `json:"addresses"`
	Alias         []string `json:"alias"`
	Jiedao        *string  `json:"jiedao"`
	RegionJw      *string  `json:"regionJw"`
	GridCode      *string  `json:"gridCode"`
	GridName      *string  `json:"gridName"`
	Lng           *float64 `json:"lng"`
	Lat           *float64 `json:"lat"`
	PointX        *float64 `json:"pointX"`
	PointY        *float64 `json:"pointY"`
	CommunityId   *int     `json:"communityId"`
	CommunityName *string  `json:"communityName"`
	VillageId     *int     `json:"villageId"`
	VillageName   *string  `json:"villageName"`
	Address       *string  `json:"address,omitempty"`
	UpdatedAt     string   `json:"updatedAt"`
}

type GisVillage struct {
	Id          int      `json:"id"`
	Name        string   `json:"name"`
	Jiedao      *string  `json:"jiedao"`
	TypeName    string   `json:"typeName"`
	Source      *string  `json:"source"`
	Addresses   []string `json:"addresses"`
	CenterLng   *float64 `json:"centerLng"`
	CenterLat   *float64 `json:"centerLat"`
	Geometry    string   `json:"geometry,omitempty"`
	GridName    *string  `json:"gridName"`
	GridCode    *string  `json:"gridCode"`
	Alias       []string `json:"alias"`
	RegionJw    *string  `json:"regionJw"`
	UpdatedAt   string   `json:"updatedAt"`
	HasGeometry bool     `json:"hasGeometry"`
	PoiCount    int      `json:"poiCount"`
}

type GisGeometry struct {
	Id        int      `json:"id"`
	Kind      string   `json:"kind"`
	Name      string   `json:"name"`
	Geometry  string   `json:"geometry"`
	CenterLng *float64 `json:"centerLng"`
	CenterLat *float64 `json:"centerLat"`
}

type GisGridsReq struct {
	g.Meta  `path:"/gis/grids" method:"get" tags:"GIS" summary:"网格列表"`
	Keyword string `json:"keyword" in:"query" p:"关键字" v:"max-length:128"`
	Kind    string `json:"kind" in:"query" p:"网格种类" v:"max-length:32"`
	Jiedao  string `json:"jiedao" in:"query" p:"街镇" v:"max-length:64"`
}
type GisGridsRes struct {
	Rows []*GisGrid `json:"rows"`
}

type GisGridReq struct {
	g.Meta `path:"/gis/grids/{id}" method:"get" tags:"GIS" summary:"网格详情"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:32"`
}
type GisGridRes = GisGrid

type GisGridInput struct {
	Kind       *string  `json:"kind" p:"网格种类" v:"max-length:16"`
	Level      *int     `json:"level" p:"层级" v:"in:1,2,3"`
	Code       *string  `json:"code" p:"编码" v:"max-length:64"`
	Name       *string  `json:"name" p:"名称" v:"max-length:255"`
	ParentCode *string  `json:"parentCode" p:"上级编码" v:"max-length:64"`
	Jiedao     *string  `json:"jiedao" p:"街镇" v:"max-length:64"`
	Ztype      *string  `json:"ztype" p:"细分类型" v:"max-length:32"`
	AreaMeters *float64 `json:"areaMeters" p:"面积"`
	CenterLng  *float64 `json:"centerLng" p:"中心经度"`
	CenterLat  *float64 `json:"centerLat" p:"中心纬度"`
	Geometry   *string  `json:"geometry" p:"几何 WKT"`
	Attrs      *string  `json:"attrs" p:"扩展属性"`
}

type GisUpdateGridReq struct {
	g.Meta `path:"/gis/grids/{id}" method:"put" tags:"GIS" summary:"编辑网格"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:32"`
	GisGridInput
}
type GisUpdateGridRes = GisGrid

type GisDeleteReq struct {
	g.Meta `path:"/gis/{kind}/{id}" method:"delete" tags:"GIS" summary:"删除 GIS 记录"`
	Kind   string `json:"kind" in:"path" p:"数据类型" v:"required|in:grids,communities,buildings,pois,villages"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:32"`
}
type GisDeleteRes struct {
	Removed int `json:"removed"`
}

type GisCollectReq struct {
	g.Meta `path:"/gis/{kind}/{id}/collect" method:"post" tags:"GIS" summary:"重新采集点位或面数据"`
	Kind   string `json:"kind" in:"path" p:"数据类型" v:"required|in:grids,communities,buildings,pois,villages"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:32"`
}
type GisCollectRes struct {
	Ok      bool   `json:"ok"`
	Message string `json:"message"`
}

type GisCommunitiesReq struct {
	g.Meta  `path:"/gis/communities" method:"get" tags:"GIS" summary:"小区列表"`
	Keyword string `json:"keyword" in:"query" p:"关键字" v:"max-length:128"`
	Jiedao  string `json:"jiedao" in:"query" p:"街镇" v:"max-length:64"`
}
type GisCommunitiesRes struct {
	Rows []*GisCommunity `json:"rows"`
}

type GisCommunityReq struct {
	g.Meta `path:"/gis/communities/{id}" method:"get" tags:"GIS" summary:"小区详情"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:32"`
}
type GisCommunityRes = GisCommunity

type GisCommunityInput struct {
	Name      string    `json:"name" p:"名称" v:"required|max-length:255"`
	RegionXq  *string   `json:"regionXq" p:"接口小区名" v:"max-length:255"`
	Jiedao    *string   `json:"jiedao" p:"街镇" v:"max-length:64"`
	TypeName  *string   `json:"typeName" p:"类型" v:"max-length:32"`
	Source    *string   `json:"source" p:"来源" v:"max-length:16"`
	Addresses *[]string `json:"addresses" p:"地址"`
	CenterLng *float64  `json:"centerLng" p:"中心经度"`
	CenterLat *float64  `json:"centerLat" p:"中心纬度"`
	Geometry  *string   `json:"geometry" p:"几何 WKT"`
	GridName  *string   `json:"gridName" p:"网格名称" v:"max-length:64"`
	GridCode  *string   `json:"gridCode" p:"网格编码" v:"max-length:32"`
	Alias     *[]string `json:"alias" p:"别名"`
	RegionJw  *string   `json:"regionJw" p:"居委会" v:"max-length:64"`
}

type GisUpdateCommunityReq struct {
	g.Meta `path:"/gis/communities/{id}" method:"put" tags:"GIS" summary:"编辑小区"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:32"`
	GisCommunityInput
}
type GisUpdateCommunityRes = GisCommunity

type GisBuildingsReq struct {
	g.Meta  `path:"/gis/communities/{id}/buildings" method:"get" tags:"GIS" summary:"小区楼栋列表"`
	Id      string `json:"id" in:"path" p:"小区 ID" v:"required|max-length:32"`
	Keyword string `json:"keyword" in:"query" p:"关键字" v:"max-length:128"`
}
type GisBuildingsRes struct {
	Rows []*GisBuilding `json:"rows"`
}

type GisBuildingReq struct {
	g.Meta `path:"/gis/buildings/{id}" method:"get" tags:"GIS" summary:"楼栋详情"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:32"`
}
type GisBuildingRes = GisBuilding

type GisBuildingInput struct {
	Uid           *string  `json:"uid" p:"UID" v:"max-length:64"`
	BuildingNo    *string  `json:"buildingNo" p:"楼栋编号" v:"max-length:32"`
	TypeName      *string  `json:"typeName" p:"类型" v:"max-length:32"`
	CenterLng     *float64 `json:"centerLng" p:"中心经度"`
	CenterLat     *float64 `json:"centerLat" p:"中心纬度"`
	Geometry      *string  `json:"geometry" p:"几何 WKT"`
	GridName      *string  `json:"gridName" p:"网格名称" v:"max-length:64"`
	GridCode      *string  `json:"gridCode" p:"网格编码" v:"max-length:32"`
	CommunityId   *int     `json:"communityId" p:"小区 ID"`
	CommunityName *string  `json:"communityName" p:"小区名称" v:"max-length:255"`
	VillageId     *int     `json:"villageId" p:"村 ID"`
	VillageName   *string  `json:"villageName" p:"村名称" v:"max-length:255"`
}

type GisUpdateBuildingReq struct {
	g.Meta `path:"/gis/buildings/{id}" method:"put" tags:"GIS" summary:"编辑楼栋"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:32"`
	GisBuildingInput
}
type GisUpdateBuildingRes = GisBuilding

type GisPoisReq struct {
	g.Meta    `path:"/gis/pois" method:"get" tags:"GIS" summary:"POI 列表"`
	Keyword   string `json:"keyword" in:"query" p:"关键字" v:"max-length:128"`
	Exttype   string `json:"exttype" in:"query" p:"要素类型" v:"max-length:32"`
	Jiedao    string `json:"jiedao" in:"query" p:"街镇" v:"max-length:64"`
	TypeName  string `json:"typeName" in:"query" p:"分类" v:"max-length:255"`
	Community int    `json:"community" in:"query" p:"小区 ID"`
	Village   int    `json:"village" in:"query" p:"村 ID"`
}
type GisPoisRes struct {
	Rows []*GisPoi `json:"rows"`
}

type GisPoiReq struct {
	g.Meta `path:"/gis/pois/{id}" method:"get" tags:"GIS" summary:"POI 详情"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:32"`
}
type GisPoiRes = GisPoi

type GisPoiInput struct {
	Name          *string   `json:"name" p:"名称" v:"max-length:255"`
	TypeName      *string   `json:"typeName" p:"分类" v:"max-length:255"`
	Exttype       *string   `json:"exttype" p:"要素类型" v:"max-length:32"`
	Addresses     *[]string `json:"addresses" p:"地址"`
	Alias         *[]string `json:"alias" p:"别名"`
	Jiedao        *string   `json:"jiedao" p:"街镇" v:"max-length:64"`
	RegionJw      *string   `json:"regionJw" p:"居委会" v:"max-length:64"`
	GridCode      *string   `json:"gridCode" p:"网格编码" v:"max-length:32"`
	GridName      *string   `json:"gridName" p:"网格名称" v:"max-length:64"`
	Lng           *float64  `json:"lng" p:"经度"`
	Lat           *float64  `json:"lat" p:"纬度"`
	PointX        *float64  `json:"pointX" p:"X"`
	PointY        *float64  `json:"pointY" p:"Y"`
	CommunityId   *int      `json:"communityId" p:"小区 ID"`
	CommunityName *string   `json:"communityName" p:"小区名称" v:"max-length:255"`
	VillageId     *int      `json:"villageId" p:"村 ID"`
	VillageName   *string   `json:"villageName" p:"村名称" v:"max-length:255"`
}

type GisUpdatePoiReq struct {
	g.Meta `path:"/gis/pois/{id}" method:"put" tags:"GIS" summary:"编辑 POI"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:32"`
	GisPoiInput
}
type GisUpdatePoiRes = GisPoi

type GisVillagesReq struct {
	g.Meta  `path:"/gis/villages" method:"get" tags:"GIS" summary:"村列表"`
	Keyword string `json:"keyword" in:"query" p:"关键字" v:"max-length:128"`
	Jiedao  string `json:"jiedao" in:"query" p:"街镇" v:"max-length:64"`
}
type GisVillagesRes struct {
	Rows []*GisVillage `json:"rows"`
}

type GisVillageReq struct {
	g.Meta `path:"/gis/villages/{id}" method:"get" tags:"GIS" summary:"村详情"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:32"`
}
type GisVillageRes = GisVillage

type GisVillageInput struct {
	Name      string    `json:"name" p:"名称" v:"required|max-length:255"`
	Jiedao    *string   `json:"jiedao" p:"街镇" v:"max-length:64"`
	TypeName  *string   `json:"typeName" p:"类型" v:"max-length:32"`
	Source    *string   `json:"source" p:"来源" v:"max-length:16"`
	Addresses *[]string `json:"addresses" p:"地址"`
	CenterLng *float64  `json:"centerLng" p:"中心经度"`
	CenterLat *float64  `json:"centerLat" p:"中心纬度"`
	Geometry  *string   `json:"geometry" p:"几何 WKT"`
	GridName  *string   `json:"gridName" p:"网格名称" v:"max-length:64"`
	GridCode  *string   `json:"gridCode" p:"网格编码" v:"max-length:32"`
	Alias     *[]string `json:"alias" p:"别名"`
	RegionJw  *string   `json:"regionJw" p:"村委会" v:"max-length:64"`
}

type GisUpdateVillageReq struct {
	g.Meta `path:"/gis/villages/{id}" method:"put" tags:"GIS" summary:"编辑村"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:32"`
	GisVillageInput
}
type GisUpdateVillageRes = GisVillage

type GisGeometriesReq struct {
	g.Meta `path:"/gis/geometries" method:"get" tags:"GIS" summary:"批量取几何"`
	Kind   string `json:"kind" in:"query" p:"数据类型" v:"required|in:grid,community,building,village"`
	Ids    string `json:"ids" in:"query" p:"ID 列表" v:"required|max-length:20000"`
}
type GisGeometriesRes struct {
	Rows []*GisGeometry `json:"rows"`
}
