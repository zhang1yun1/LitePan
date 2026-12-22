package api

import "testing"

func TestFavoriteItemsFromDTOPreservesIDs(t *testing.T) {
	items := favoriteItemsFromDTO([]favoriteItemDTO{
		{ID: "电影 ", Name: "电影 ", Crumbs: []favoriteCrumbDTO{{ID: "root ", Name: "根目录 "}}},
	})
	if len(items) != 1 || items[0].ID != "电影 " || items[0].Crumbs[0].ID != "root " {
		t.Fatalf("接口转换不应裁掉收藏 ID：%+v", items)
	}
}
