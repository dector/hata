package webui

import (
	"crypto/sha256"
	"fmt"
	"net/url"
	"strconv"
)

func appShoppingCardID(list AppShoppingListData) string {
	hash := sha256.Sum256([]byte(list.HouseID + "\x00" + list.ID))
	return fmt.Sprintf("shopping-card-%x", hash[:12])
}

func appShoppingItemID(list AppShoppingListData, itemID string) string {
	hash := sha256.Sum256([]byte(itemID))
	return fmt.Sprintf("%s-item-%x", appShoppingCardID(list), hash[:12])
}

func appShoppingActionPath(list AppShoppingListData, action string) string {
	return "/app/houses/" + url.PathEscape(list.HouseID) + "/shopping/" + url.PathEscape(list.ID) + "/" + action
}

// Add is not idempotent: a lost response must not automatically replay the insert.
func appShoppingAddAction(list AppShoppingListData) string {
	return "@post(" + strconv.Quote(appShoppingActionPath(list, "add")) + ", {contentType: 'form', selector: " + strconv.Quote("#"+appShoppingCardID(list)+"-add") + ", retry: 'never', retryMaxCount: 0, openWhenHidden: true})"
}

func appShoppingListPath(list AppShoppingListData) string {
	return shoppingListHousePath(ShoppingListPath(list.ID), list.HouseID)
}

func shoppingListHousePath(path, houseID string) string {
	return path + "?house=" + url.QueryEscape(houseID)
}
